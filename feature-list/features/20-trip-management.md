# Trip Management

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| ATR-01 | **Create trip.** Assign route and bus; set departure, arrival and ticket price. | A | P0 | Arrival is after departure. Departure is in the future. Bus is active and not on an overlapping trip. Price is above zero. | BUS-03, RTE-01 |
| ATR-02 | **Trip list.** Filter by date, route and status. | A | P0 | Each row shows seats sold against capacity. | ATR-01 |
| ATR-03 | **Edit trip.** Change trip data within safe limits. | A | P0 | Without bookings every field is editable. With bookings, bus and price are locked; time changes show on existing tickets. | ATR-01 |
| ATR-04 | **Trip status.** Scheduled, Departed, Completed, Cancelled. | A | P0 | Only valid transitions are offered. Departed and Completed trips are not bookable or cancellable by customers. | ATR-01 |
| ATR-05 | **Open and close booking.** | A | P0 | Closed trips leave search results and reject new holds. Existing holds and bookings are unaffected. | ATR-01 |
| ATR-06 | **Cancel or delete trip.** | A | P0 | Cancelling a trip cancels its bookings, invalidates tickets and releases holds, after a confirmation that shows how many bookings are affected. Delete is allowed only with no bookings. | ATR-04, TKT-06 |
| ATR-07 | **Manage seat availability.** Block and unblock seats on a trip, with an occupancy map. | A | P1 | Blocked seats cannot be selected and update live maps. Held or booked seats cannot be blocked. | SEAT-01, SSE-01 |

Staff assignment to trips is covered by STF-06 in 22-staff-management.md.
