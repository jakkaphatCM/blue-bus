import type {
  BookingPassenger,
  BookingRefund,
  BookingSeat,
  BookingStatus,
  CancellationBlock,
  CancellationReason,
  Payment,
  PaymentStatus,
} from "@/types/booking";
import type { TripSummary } from "@/types/trip";

/** Which gateway the API takes payments through (its config, not the order's). */
export type PaymentGateway = "simulator" | "omise";

/** An order's own status; it is `paid` once its one payment confirmed every booking. */
export type OrderStatus = "pending_payment" | "paid" | "expired" | "cancelled";

/**
 * One booking of an order: one trip with its seats (bus order) and its own
 * passengers. `trip.price` and the seat prices are the amounts stored at
 * booking time; `total` is this booking's share of the order.
 */
export interface OrderBooking {
  id: string;
  reference: string;
  status: BookingStatus;
  trip: TripSummary;
  seats: BookingSeat[];
  passengers: BookingPassenger[];
  /** Decimal string. */
  total: string;
  /** 24 hours before this booking's departure. */
  requestDeadline: string;
  /** This booking's own refund; null until it is refunded. */
  refund: BookingRefund | null;
  /** Why this booking was cancelled; null until then. */
  cancellationReason: CancellationReason | null;
  /** This booking's own trip is cancelled (see `Booking.tripCancelled`). */
  tripCancelled: boolean;
}

/**
 * One checkout (`POST /orders`, `GET /orders/current`, `GET /orders/{id}`):
 * the hold, deadline, total and payment attempts, with one booking per trip
 * in departure order. Times are RFC 3339; `serverTime` is the API's now when
 * it answered.
 */
export interface Order {
  id: string;
  status: OrderStatus;
  /** When the order was placed. */
  createdAt: string;
  expiresAt: string;
  serverTime: string;
  contact: { phone: string; email: string };
  /** Decimal string: every booking of the order. */
  total: string;
  paidAt: string | null;
  cancelledAt: string | null;
  cancellationReason: CancellationReason | null;
  /** Whether the owner may cancel the unpaid order now; `reason` is null when allowed. */
  cancellation: { allowed: boolean; reason: CancellationBlock | null };
  bookings: OrderBooking[];
  /** Attempts, newest first; `status` is the shown status. */
  payments: Payment[];
  /** The order-level payment summary. */
  paymentStatus: PaymentStatus;
  /** Which payment form the pay page shows. */
  paymentGateway: PaymentGateway;
}

/** The current order as cached on the client, with when it arrived (device clock). */
export interface OrderSnapshot {
  order: Order | null;
  receivedAt: number;
}
