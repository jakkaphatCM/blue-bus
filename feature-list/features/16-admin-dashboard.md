# Admin Dashboard

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| ADB-01 | **Booking totals and status summary.** Total bookings and count per status. | A | P0 | Counts match the booking list under the same filter. | ABK-01 |
| ADB-02 | **Upcoming trips.** Next departures with seats sold against capacity. | A | P0 | Shows the next 10 trips with occupancy; each links to the trip. | ATR-02 |
| ADB-03 | **Basic revenue.** Sum of confirmed, paid bookings for today, last 7 days and all time. | A | P1 | Cancelled and expired bookings are excluded. Amounts show in THB. | ADB-01 |
| ADB-04 | **Today's check-in summary.** Checked in against expected for today's trips. | A | P2 | Numbers match the staff view. | CHK-04 |

Simplified approach: counts and simple sums, no charts.
