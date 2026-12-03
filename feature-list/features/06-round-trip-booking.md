# Round-trip Booking

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| RT-01 | **Round-trip search.** Adds a return date and searches the reverse route. | U | P0 | Return date cannot be before the departure date. Both legs use the same passenger count. | SRCH-01 |
| RT-02 | **Two-step leg selection.** Choose outbound, then return, with a running summary. | U | P0 | Return trips departing before the outbound arrival are not selectable. The user can go back and change the outbound. | RT-01 |
| RT-03 | **Seat selection per leg.** Pick seats for each leg separately. | U | P0 | The return leg requires exactly as many seats as the outbound leg (the passenger count). Seat choices on one leg do not affect the other. | SEAT-02 |
| RT-04 | **Single round-trip booking.** One booking, one reference, one payment, two legs. | U | P0 | Total equals the sum of both legs. Booking is created for both legs or neither. | BKG-03, HOLD-07 |
| RT-05 | **No return available.** Handle a date with no return trips. | U | P1 | User sees a message and can change the return date or continue as one-way. | RT-02 |

Simplified approach: the return is the reverse route; one booking, one payment and one hold deadline cover both legs; cancellation applies to the whole booking only.
