// Mirrors apps/blue-bus-api responseForm (admin_booking.go, booking.go).
import type { StationRef } from "@/lib/station-label";

export type { StationRef };

export type BookingStatus = "pending_payment" | "confirmed" | "travelled" | "cancelled" | "expired";
export const BOOKING_STATUSES: readonly BookingStatus[] = [
  "pending_payment",
  "confirmed",
  "travelled",
  "cancelled",
  "expired",
];
export type BookingStatusFilter = BookingStatus;
/**
 * A booking read's `status` (the API's StatusAt): never `travelled`, which
 * only the list returns; the page derives it with `shownBookingStatus`.
 */
export type BookingDetailStatus = Exclude<BookingStatus, "travelled">;

export type PaymentStatus =
  "pending" | "failed" | "succeeded" | "refund_required" | "refunded" | "expired";
export const PAYMENT_STATUSES: readonly PaymentStatus[] = [
  "pending",
  "failed",
  "succeeded",
  "refund_required",
  "refunded",
  "expired",
];
export type PaymentStatusFilter = PaymentStatus;

export type FailureReason =
  | "card_declined"
  | "insufficient_funds"
  | "bank_unavailable"
  | "expired_card"
  | "payment_cancelled";

export type PaymentGateway = "simulator" | "omise";
export type RefundJobStatus = "pending" | "succeeded" | "failed";
export type TripStatus = "scheduled" | "departed" | "completed" | "cancelled";
export type TicketStatus = "valid" | "used" | "cancelled" | "expired";
export type CancellationReason =
  "customer" | "replaced" | "request_approved" | "admin" | "trip_cancelled";
export type AdminCancelReason = "not_confirmed" | "trip_cancelled" | "departed" | "checked_in";
export const ADMIN_CANCEL_REASONS: readonly AdminCancelReason[] = [
  "not_confirmed",
  "trip_cancelled",
  "departed",
  "checked_in",
];

export type TimelineKind =
  | "created"
  | "payment_submitted"
  | "payment_result"
  | "confirmed"
  | "request_created"
  | "request_withdrawn"
  | "request_approved"
  | "request_rejected"
  | "request_lapsed"
  | "checked_in"
  | "cancelled"
  | "refunded"
  | "expired";
export const TIMELINE_KINDS: readonly TimelineKind[] = [
  "created",
  "payment_submitted",
  "payment_result",
  "confirmed",
  "request_created",
  "request_withdrawn",
  "request_approved",
  "request_rejected",
  "request_lapsed",
  "checked_in",
  "cancelled",
  "refunded",
  "expired",
];

export type ActorKind = "person" | "system" | "unknown";

export interface TimelineActor {
  kind: ActorKind;
  /** Empty unless `kind` is person. */
  name: string;
  role: string;
}

export interface TimelineEvent {
  kind: TimelineKind;
  at: string;
  actor: TimelineActor;
  /** camelCase keys that depend on `kind`. */
  data: Record<string, unknown>;
}

export interface BookingListItem {
  id: string;
  reference: string;
  status: BookingStatus;
  paymentStatus: PaymentStatus;
  /** Decimal string. */
  total: string;
  createdAt: string;
  customer: { name: string; email: string };
  trip: { id: string; departureAt: string; origin: StationRef; destination: StationRef };
  /** Set only when a passenger name (not the account) matched the search. */
  matchedPassenger: string | null;
  hasPendingRequest: boolean;
}

export interface Pagination {
  total: number;
  previousPage: number | null;
  currentPage: number;
  nextPage: number | null;
  lastPage: number | null;
  perPage: number;
}

export interface BookingPage {
  items: BookingListItem[];
  pagination: Pagination;
}

export type IdDocType = "national_id" | "passport";

export interface BookingPassenger {
  position: number;
  fullName: string;
  idType: IdDocType;
  /** The API never returns the full number. */
  idLast4: string;
}

export interface TripSummary {
  id: string;
  departureAt: string;
  arrivalAt: string;
  /** Decimal string. */
  price: string;
  busType: "standard" | "vip";
  layout: "2-2" | "2-1";
  origin: StationRef;
  destination: StationRef;
  seatsLeft: number;
  capacity: number;
}

export interface BookingLeg {
  trip: TripSummary;
  seats: { seatNo: string; passengerPosition: number; price: string }[];
  subtotal: string;
}

export interface Ticket {
  id: string;
  status: TicketStatus;
  passengerPosition: number;
  legIndex: number;
  seatNo: string;
  qrToken: string | null;
  checkedInAt: string | null;
}

export interface BookingRefund {
  /** Decimal string. */
  amount: string;
  refundedAt: string;
}

export interface CancellationRequestView {
  id: string;
  status: "pending" | "approved" | "rejected" | "withdrawn" | "lapsed";
  reason: "change_of_plans" | "illness_emergency" | "wrong_booking" | "other";
  note: string | null;
  createdAt: string;
  decidedAt: string | null;
  decisionNote: string | null;
}

export interface CustomerCancellation {
  kind: "request" | null;
  allowed: boolean;
  reason: string | null;
  deadline: string | null;
  requestDeadline: string;
  request: CancellationRequestView | null;
}

export interface BookingAttempt {
  id: string;
  status: PaymentStatus;
  /** Decimal string. */
  amount: string;
  failureReason: FailureReason | null;
  createdAt: string;
  resolvedAt: string | null;
  /** The callback landed after the order's deadline. */
  late: boolean;
  gateway: PaymentGateway;
  /** Omise charge ID; null for the simulator. */
  gatewayChargeId: string | null;
  /** The gateway's raw failure code, when it gave one. */
  gatewayFailureCode: string | null;
}

/** A refund job: this booking's own, or a whole-attempt one of its order. */
export interface GatewayRefund {
  id: string;
  /** Decimal string. */
  amount: string;
  status: RefundJobStatus;
  gatewayRefundId: string | null;
  lastError: string | null;
  createdAt: string;
}

export interface BookingDetail {
  id: string;
  reference: string;
  orderId: string;
  status: BookingDetailStatus;
  expiresAt: string;
  serverTime: string;
  contact: { phone: string; email: string };
  passengers: BookingPassenger[];
  legs: BookingLeg[];
  total: string;
  paymentStatus: PaymentStatus;
  latestPaymentStatus: PaymentStatus | null;
  refund: BookingRefund | null;
  pendingOrder: { total: string; others: { reference: string; total: string }[] } | null;
  confirmedAt: string | null;
  tickets: Ticket[];
  cancelledAt: string | null;
  cancellationReason: CancellationReason | null;
  cancellation: CustomerCancellation;
  tripCancelled: boolean;
  customer: { id: string; name: string; email: string };
  attempts: BookingAttempt[];
  gatewayRefunds: GatewayRefund[];
  order: { id: string; total: string; others: { id: string; reference: string; total: string }[] };
  tripStatus: TripStatus;
  busPlate: string;
  adminCancel: { allowed: boolean; reason: AdminCancelReason | null };
  cancelledBy: TimelineActor | null;
  /** Admin-only; set only for reason `admin`. */
  cancellationNote: string | null;
  timeline: TimelineEvent[];
}

/** A trip of one day, as the filter's trip picker needs it. */
export interface DayTrip {
  id: string;
  departureAt: string;
  status: TripStatus;
  origin: StationRef;
  destination: StationRef;
  busPlate: string;
}

/** What the trip filter needs to name a trip: a day's trip or a list row's trip. */
export type TripRef = Pick<DayTrip, "id" | "departureAt" | "origin" | "destination">;

export const NOTE_MAX = 500;

export type TicketLang = "th" | "en";
