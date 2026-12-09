# Round-trip Booking

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| RT-01 | **Round-trip search.** Adds a return date and searches the reverse route. | U | P0 | Return date cannot be before the departure date. Both legs use the same passenger count. | SRCH-01 |
| RT-02 | **Two-step leg selection.** Choose outbound, then return, with a running summary. | U | P0 | Return trips departing before the outbound arrival are not selectable. The user can go back and change the outbound. | RT-01 |
| RT-03 | **Seat selection per leg.** Pick seats for each leg separately. | U | P0 | The return leg requires exactly as many seats as the outbound leg (the passenger count). Seat choices on one leg do not affect the other. | SEAT-02 |
| RT-04 | **Round trip bought in one checkout.** Two bookings, one per trip, paid with one payment. | U | P0 | Total due equals the sum of both bookings. Both are created together or neither; before payment they share one deadline and expire, are cancelled and are replaced together; a payment confirms both or neither and is refunded in full otherwise. After payment each booking has its own reference, tickets, cancellation and refund. | BKG-03, HOLD-07 |
| RT-05 | **No return available.** Handle a date with no return trips. | U | P1 | User sees a message and can change the return date or continue as one-way. | RT-02 |

Simplified approach: the return is the reverse route; one hold, one checkout (an order) and one payment cover both trips, and the customer ends up with two ordinary one-way bookings. Before payment the two are one unit (one deadline; they expire, are cancelled and are replaced together); after payment each is cancelled and refunded on its own, and only the order page shows that they were bought together.
