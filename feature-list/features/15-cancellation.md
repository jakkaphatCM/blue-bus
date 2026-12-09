# Cancellation

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| CXL-01 | **Request cancellation of a confirmed booking.** Customer requests cancellation; an Admin approves before anything changes. | U | P0 | Requests are accepted until 1 day before the booking's trip departs. While the request is pending tickets and seats are unchanged. When an Admin approves, the booking is Cancelled, seats are free on live maps, tickets are invalid and the payment shows Refunded (simulated). A request still pending at departure lapses and the booking stays Confirmed. The customer can withdraw a pending request. | MYB-03, SSE-01 |
| CXL-02 | **Cancel pending booking.** Abandon an unpaid order. | U | P0 | Hold is released immediately and every booking of the order shows Cancelled. | BKG-03 |
| CXL-03 | **Cancellation rules display.** Explain why a booking cannot be cancelled. | U | P0 | Ineligible bookings show the reason: past cutoff, departed, already checked in, already cancelled, request pending, request rejected (final) or request lapsed. A booking made inside the last day warns before payment that it cannot be cancelled afterwards. | CXL-01 |
| CXL-04 | **Round-trip bookings cancel separately.** Each booking of a round trip is cancelled and refunded on its own; before payment the whole order is cancelled. | U | P0 | Approving one booking's request refunds that booking's total only; the other booking stays Confirmed with its tickets. Each booking's cutoff and lapse follow its own trip's departure. | CXL-01, RT-04 |
| CXL-05 | **Simulated refund status.** Paid bookings show a refund state after cancellation. | U, A | P1 | Payment status becomes "Refunded (simulated)" when the Admin approves the request. No money movement is implied anywhere in the UI. | CXL-01, PAY-06 |
| CXL-06 | **Admin cancels a booking.** Moved to feature 21 (admin booking management). | A | P1 | See feature 21. | ABK-04 |
| CXL-07 | **Admin reviews cancellation requests.** Queue of pending requests with a decision. | A | P0 | Admin sees reason, note, the customer's earlier requests and paid bookings; approves, or rejects with a required note the customer sees. Staff cannot decide. An Admin can decide until the booking's trip departs. | CXL-01 |

Simplified approach: one fixed cutoff rule; refund is shown as a status only. Reasons come from a fixed list (change of plans, illness or emergency, wrong booking, other) plus an optional note, required for other.
