# Check-in

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| CHK-01 | **Check in by QR.** Confirm boarding from a valid scan. | S | P0 | A valid result offers one "Check in" action. Success updates the manifest and summary. | QR-02 |
| CHK-02 | **Duplicate check-in prevention.** | S | P0 | A second attempt shows the earlier time and staff member and changes nothing. Two devices scanning at once produce one check-in. | CHK-01 |
| CHK-03 | **Manual check-in.** From reference lookup or a manifest row. | S | P0 | Applies the same validity rules as a QR scan. The check-in is recorded as manual. | QR-05, MAN-01 |
| CHK-04 | **Check-in status.** Per ticket, visible to staff, Admin and the customer. | U, A, S | P0 | Status reads Not checked in or Checked in, with time. | CHK-01 |
| CHK-05 | **Check-in record.** Time, staff member and method stored for every check-in. | System | P0 | Every check-in has all three values. Records survive staff deactivation. | CHK-01 |
| CHK-06 | **Check-in history view.** Chronological list per trip. | S, A | P1 | Shows passenger, seat, time, staff member and method. | CHK-05 |
| CHK-07 | **Check-in window.** Enforce when check-in is allowed. | S | P0 | Check-in is refused before the window opens, after the trip departs, and on cancelled trips, each with its own message. | ATR-04 |
| CHK-08 | **Check in whole booking.** Check in all of a booking's passengers on this trip at once. | S | P1 | Already checked-in passengers are skipped and reported. | CHK-03 |
| CHK-09 | **Undo check-in.** Reverse a mistaken check-in. | S | P2 | Allowed before departure only, and recorded in history. | CHK-05 |
