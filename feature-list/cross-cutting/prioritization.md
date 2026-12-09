# Feature Prioritization

- P0: Critical. Must be completed for the MVP.
- P1: Important. Should be completed if time permits, still part of the intended scope.
- P2: Optional. Can be deferred without affecting the core booking lifecycle.

## Priority by module

| Module | P0 | P1 | P2 |
| --- | --- | --- | --- |
| Authentication | AUTH-01 to 07 | | |
| User Profile | PROF-01 | PROF-02 | |
| Bus Search | SRCH-01 to 03 | SRCH-04 | |
| Trip Details | TDET-01, 02 | | |
| Advanced Filters | FLT-01 to 06 | | |
| Round-trip | RT-01 to 04 | RT-05 | |
| Seat Selection | SEAT-01 to 03 | SEAT-04 | |
| Seat Reservation | HOLD-01 to 05, 07 | HOLD-06, 08 | |
| Real-time SSE | SSE-01 to 03 | SSE-04, 05 | |
| Booking | BKG-01 to 08 | | |
| Payment | PAY-01 to 03, 05 to 09 | PAY-04 | PAY-10 |
| E-Ticket | TKT-01 to 04, 06 | TKT-05 | |
| QR Verification | QR-01 to 05 | | QR-06 |
| My Booking | MYB-01 to 04 | MYB-05 | |
| Cancellation | CXL-01 to 04 | CXL-05, 06 | |
| Admin Dashboard | ADB-01, 02 | ADB-03 | ADB-04 |
| Bus Management | BUS-01 to 05 | | |
| Route Management | RTE-01, 02 | | RTE-03 |
| Station Management | STN-01 to 03 | | |
| Trip Management | ATR-01 to 06 | ATR-07 | |
| Booking Management | ABK-01 to 04 | ABK-05 | |
| Staff Management | STF-01 to 06 | STF-07 | |
| Staff Dashboard | SDB-01 to 03 | | |
| Passenger Manifest | MAN-01 | MAN-02, 03 | |
| Check-in | CHK-01 to 05, 07 | CHK-06, 08 | CHK-09 |
| Object Storage | OBJ-01 to 04 | | OBJ-05 |
| Security | SEC-01 to 07 | SEC-08 | |
| Localization | L10N-01 to 04 | L10N-05, 06 | |

## Simplified approaches for complex confirmed requirements

None of these are downgraded. Each keeps its core value at lower cost.

| Requirement | Simplified approach | What is preserved |
| --- | --- | --- |
| Google OAuth | Customers only; automatic link by matching email; no account-unlinking screen | One-click sign-up and sign-in |
| Password recovery | Emails go through a sandbox or test mail service | Full reset flow with expiring, single-use links |
| Round trip | Return is the reverse route; one order (two bookings), one payment, one hold deadline; each booking cancelled on its own after payment | Two-booking consistency and all-or-nothing payment |
| Advanced filters | Filters and sorting act on the already-loaded result set for the chosen date | Every listed filter and sort |
| Thai and English | Two fixed languages with translation keys from day one; only station names are bilingual data | Complete language switching across the app |
| Seat layout | Templates plus row count instead of a free-form editor | Different bus types with accurate seat maps |
| Staff roles and permissions | Two fixed presets (Checker, Supervisor) plus trip assignment | Meaningful access control without a permission matrix |
| Payment webhook | Built-in simulator sends a signed callback; optional duplicate trigger | Callback-driven confirmation and idempotency |
| Payment timeout | Shares the seat hold deadline | One timer for the user, one expiry rule for the system |
| Cancellation | Fixed cutoff rule; refund shown as a status only | Seat release, ticket invalidation, clear outcome |
| PDF ticket | One fixed template containing all tickets of a booking | Printable, scannable ticket |
| Dashboard | Counts and simple sums, no charts | At-a-glance operational numbers |
| Manage seat availability | Block and unblock individual seats per trip | Admin control over sellable seats |
