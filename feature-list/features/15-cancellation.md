# Cancellation

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| CXL-01 | **Cancel confirmed booking.** Customer cancels within the allowed window. | U | P0 | Allowed until 2 hours before the first leg departs. After confirmation the booking is Cancelled, seats are free on live maps and tickets are invalid. | MYB-03, SSE-01 |
| CXL-02 | **Cancel pending booking.** Abandon an unpaid booking. | U | P0 | Hold is released immediately and the booking shows Cancelled. | BKG-03 |
| CXL-03 | **Cancellation rules display.** Explain why a booking cannot be cancelled. | U | P0 | Ineligible bookings show the reason: past cutoff, departed, already checked in, or already cancelled. | CXL-01 |
| CXL-04 | **Round-trip cancellation.** Cancel the whole booking only. | U | P0 | Both legs cancel together. Once the outbound has departed the booking cannot be cancelled. | CXL-01, RT-04 |
| CXL-05 | **Simulated refund status.** Paid bookings show a refund state after cancellation. | U, A | P1 | Payment status becomes "Refunded (simulated)". No money movement is implied anywhere in the UI. | CXL-01, PAY-06 |
| CXL-06 | **Admin cancels a booking.** Cancel on a customer's behalf. | A | P1 | Same effects as CXL-01 without the cutoff rule. The booking records that Admin cancelled it. | ABK-04 |

Simplified approach: one fixed cutoff rule; refund is shown as a status only.
