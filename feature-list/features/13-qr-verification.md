# QR Verification

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| QR-01 | **Camera QR scanner.** Scan tickets with the browser camera. | S | P0 | Works on a current mobile browser over HTTPS. Denied camera permission shows guidance and the manual option. | SDB-01 |
| QR-02 | **Verification result.** Show validity with passenger, seat, trip, booking status and payment status. | S | P0 | Result is one of: valid, already checked in, cancelled, not paid, wrong trip, outside check-in window, invalid code. Each has a distinct message. | QR-01, TKT-03 |
| QR-03 | **Trip match.** Tickets are verified against the trip the staff member selected. | S | P0 | A ticket for another trip is rejected and its real trip is named. | QR-02 |
| QR-04 | **Tamper rejection.** Forged or altered codes fail. | S | P0 | A modified or self-made code returns "invalid code" and reveals no booking data. | TKT-03 |
| QR-05 | **Manual verification by reference.** Look up a booking reference when scanning is not possible. | S | P0 | Lookup lists that booking's tickets for the selected trip only. Unknown references return a neutral "not found". | BKG-04, QR-02 |
| QR-06 | **Continuous scan feedback.** Sound and colour cues for fast boarding. | S | P2 | Scanner returns to ready state after each result without reopening. | QR-01 |
