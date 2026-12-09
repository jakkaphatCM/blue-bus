// Mirrors apps/blue-bus-api responseForm (cancellation_review.go, booking.go).
import type { StationRef } from "@/lib/station-label";

export type CancellationTab = "pending" | "decided";

/** `lapsed` is shown-only: the bus left before anyone decided. */
export type CancellationRequestStatus =
  "pending" | "approved" | "rejected" | "withdrawn" | "lapsed";

export type CancellationRequestReason =
  "change_of_plans" | "illness_emergency" | "wrong_booking" | "other";

export interface CancellationRequest {
  id: string;
  status: CancellationRequestStatus;
  reason: CancellationRequestReason;
  note: string | null;
  createdAt: string;
  decidedAt: string | null;
  decisionNote: string | null;
}

export type { StationRef };

export interface QueueLeg {
  legIndex: number;
  trip: {
    id: string;
    departureAt: string;
    arrivalAt: string;
    origin: StationRef;
    destination: StationRef;
  };
}

/** One row of the queue. `serverTime` and `pendingCount` repeat on every item of a page. */
export interface CancellationQueueItem {
  request: CancellationRequest;
  bookingId: string;
  reference: string;
  customerName: string;
  customerEmail: string;
  passengerCount: number;
  firstLeg: QueueLeg;
  /** Decimal string. */
  total: string;
  /** The customer's requests created before this one, any status. */
  previousRequests: number;
  /** Null for pending, withdrawn and lapsed requests. */
  decidedByName: string | null;
  serverTime: string;
  pendingCount: number;
}

export interface CancellationQueuePage {
  items: CancellationQueueItem[];
  nextPage: number | null;
  /** From the page's items; null when the page is empty. */
  serverTime: string | null;
  /** Device clock on arrival. */
  receivedAt: number;
}

export interface CancellationCount {
  pending: number;
}

export type BookingStatus = "pending_payment" | "confirmed" | "expired" | "cancelled" | "completed";

export type PaymentStatus =
  "pending" | "succeeded" | "failed" | "expired" | "refund_required" | "refunded";

export type TicketStatus = "valid" | "used" | "cancelled" | "expired";

export interface BookingPassenger {
  position: number;
  fullName: string;
  idType: "national_id" | "passport";
  /** The API never returns the full number. */
  idLast4: string;
}

export interface BookingSeat {
  seatNo: string;
  passengerPosition: number;
  price: string;
}

export interface BookingLegTrip {
  id: string;
  departureAt: string;
  arrivalAt: string;
  price: string;
  busType: string;
  layout: string;
  origin: StationRef;
  destination: StationRef;
  seatsLeft: number;
  capacity: number;
}

export interface BookingLeg {
  trip: BookingLegTrip;
  seats: BookingSeat[];
  subtotal: string;
}

/** This booking's own refund: its total, returned when it was cancelled or its trip was. */
export interface BookingRefund {
  amount: string;
  refundedAt: string;
}

export interface Ticket {
  id: string;
  status: TicketStatus;
  passengerPosition: number;
  legIndex: number;
  seatNo: string;
  qrToken: string | null;
}

export interface Cancellation {
  kind: "cancel" | "request" | null;
  allowed: boolean;
  reason: string | null;
  deadline: string | null;
  /** First departure minus 24h. */
  requestDeadline: string;
  request: CancellationRequest | null;
}

/** The booking as its owner sees it (the review embeds the full view). */
export interface ReviewBooking {
  id: string;
  reference: string;
  status: BookingStatus;
  expiresAt: string;
  serverTime: string;
  contact: { phone: string; email: string };
  passengers: BookingPassenger[];
  legs: BookingLeg[];
  total: string;
  orderId: string;
  paymentStatus: PaymentStatus;
  /** The order's newest attempt; null when none. */
  latestPaymentStatus: PaymentStatus | null;
  refund: BookingRefund | null;
  confirmedAt: string | null;
  tickets: Ticket[];
  cancelledAt: string | null;
  cancellationReason:
    "customer" | "replaced" | "request_approved" | "admin" | "trip_cancelled" | null;
  cancellation: Cancellation;
}

export interface CancellationCustomer {
  name: string;
  email: string;
  memberSince: string;
  paidBookings: number;
  previous: Record<CancellationRequestStatus, number>;
}

/** The reviewed request; the decider's name is for Admins only (not on the customer's booking view). */
export interface ReviewRequest extends CancellationRequest {
  /** The deciding Admin's name; null for pending, withdrawn and lapsed requests. */
  decidedByName: string | null;
}

export interface CancellationReview {
  request: ReviewRequest;
  booking: ReviewBooking;
  customer: CancellationCustomer;
}
