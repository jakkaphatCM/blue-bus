# Booking Lifecycle

Conceptual status transitions. Business behavior only, no table or implementation design.

## Seat Reservation (a seat on a specific trip)

| From | To | Trigger |
| --- | --- | --- |
| Available | Held | Customer's hold succeeds |
| Held | Booked | Payment succeeds before the deadline |
| Held | Available | Hold expires, customer changes seats, pending booking is cancelled, or trip is cancelled |
| Booked | Available | Confirmed booking is cancelled |
| Available | Blocked | Admin blocks the seat |
| Blocked | Available | Admin unblocks the seat |

Rules: a seat has one state at a time. A hold past its deadline counts as Available immediately, whether or not cleanup has run. Held and Booked seats cannot be blocked.

## Booking

| From | To | Trigger |
| --- | --- | --- |
| (none) | Pending Payment | Customer confirms passenger details on a live hold |
| Pending Payment | Confirmed | Payment success processed before the deadline |
| Pending Payment | Expired | Deadline passes without successful payment |
| Pending Payment | Cancelled | Customer cancels it at once (abandons or replaces it), or Admin cancels the trip |
| Confirmed | Cancelled | Admin approves the customer's cancellation request, or Admin cancels, or Admin cancels the trip |
| Confirmed | Completed | Trip (last leg for round trips) is marked Completed |

Rules: Expired, Cancelled and Completed are final. A round-trip booking has one status covering both legs.

## Cancellation request (a paid booking)

| From | To | Trigger |
| --- | --- | --- |
| (none) | Pending | Customer requests, until 1 day before the first leg departs |
| Pending | Approved | Admin approves; the booking becomes Cancelled and the payment Refunded (simulated) |
| Pending | Rejected | Admin rejects with a note; final, no new request for that booking |
| Pending | Withdrawn | Customer withdraws; may request again before the cutoff |
| Pending | Lapsed | First leg departs undecided (derived from time); the booking stays Confirmed |

Rules: while a request is Pending, tickets and seats are unchanged. One pending request per booking.

## Payment

| From | To | Trigger |
| --- | --- | --- |
| (none) | Pending | Booking created |
| Pending | Succeeded | Valid success callback before the deadline |
| Pending | Failed | Failure callback |
| Failed | Pending | Customer retries while the hold is alive |
| Pending or Failed | Expired | Deadline passes |
| Expired | Refund Required (simulated) | Success callback arrives after the deadline |
| Succeeded | Refunded (simulated) | Booking or trip is cancelled |

Rules: Succeeded is reached at most once per booking. Repeated callbacks never change a final state.

## Ticket

| From | To | Trigger |
| --- | --- | --- |
| (none) | Valid | Booking confirmed |
| Valid | Used | Passenger checked in |
| Valid | Cancelled | Booking or trip cancelled |
| Valid | Expired | Trip completed without check-in |
| Used | Valid | Check-in undone (P2 only) |

Rules: only Valid tickets pass verification. Each ticket belongs to one passenger, one seat and one trip leg.

## Check-in (per ticket)

| From | To | Trigger |
| --- | --- | --- |
| Not Checked In | Checked In | Staff checks in by QR or manually inside the window |
| Checked In | Checked In | Repeat attempt; no change, earlier record shown |
| Checked In | Not Checked In | Undo before departure (P2 only) |
| Not Checked In | No-show | Trip departs without check-in (display only) |

Rules: check-in requires a Valid ticket, a Confirmed booking, a Succeeded payment, the matching trip and an authorized staff member.
