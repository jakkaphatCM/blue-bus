# MVP Summary

## 1. MVP feature checklist

- [ ] Register, login, logout, password recovery, Google sign-in, role-based access
- [ ] Profile view and edit
- [ ] Thai and English switching with localized dates, times and THB
- [ ] One-way and round-trip search with results and trip details
- [ ] Price, departure time, bus type and available-seat filters; sort by price and time
- [ ] Seat map with multi-seat selection
- [ ] Atomic seat hold with 10-minute countdown and automatic expiry
- [ ] Live seat updates over SSE with reconnect and resync
- [ ] Passenger details, review, booking creation with reference and status
- [ ] Round-trip as two bookings bought in one checkout, one payment
- [ ] Simulated payment: success, failure, timeout, callback, idempotent confirmation
- [ ] E-ticket with signed QR code and downloadable PDF
- [ ] My Booking: upcoming, history, details, ticket access
- [ ] Cancellation with seat release and ticket invalidation
- [ ] Admin dashboard counts and upcoming trips
- [ ] Bus (with layout template and images), route, station and trip management
- [ ] Booking list, search, filter and details for Admin
- [ ] Staff accounts, presets, activation and trip assignment
- [ ] Staff dashboard, manifest, QR scan, manual lookup, check-in with duplicate prevention
- [ ] Object storage with presigned upload and download
- [ ] Server-side authorization, ownership checks, input and file validation
- [ ] Integration tests for the concurrency, expiry and idempotency cases

## 2. Top 10 highest-risk features

| # | Feature | Risk |
| --- | --- | --- |
| 1 | Concurrent seat hold (HOLD-01, HOLD-02) | Subtle double-booking bugs that only appear under load |
| 2 | Hold expiry and its race with payment (HOLD-04, PAY-09) | Seats stuck as held, or paid bookings without seats |
| 3 | Round-trip consistency (RT-04, HOLD-07) | Half-held or half-booked trips after a partial failure |
| 4 | Idempotent payment confirmation (PAY-08) | Duplicate tickets or payments from repeated callbacks |
| 5 | SSE reconnect and resync (SSE-02) | Stale maps after network drops; hosting limits on long connections |
| 6 | Camera QR scanning (QR-01) | Browser permission and device differences; requires HTTPS |
| 7 | PDF ticket with Thai text (TKT-04) | Thai fonts and line-breaking often render incorrectly |
| 8 | Google OAuth (AUTH-04) | Redirect configuration and account-linking edge cases |
| 9 | Presigned upload (OBJ-01, OBJ-04) | Cross-origin setup and orphaned or broken files |
| 10 | Trip cancellation cascade (ATR-06) | Many bookings, seats and tickets must change together |

## 3. Features likely to consume the most time

1. Seat hold, expiry and concurrency handling with its tests.
2. The end-to-end checkout: passenger details, booking, payment simulation and confirmation.
3. Seat map with live SSE updates and reconnect handling.
4. Round-trip across search, seats, hold, booking and tickets.
5. Admin management screens: five modules of list, form and validation work.
6. E-ticket PDF generation and storage.
7. Localization of every screen, message and status in two languages.
8. Staff scanner, verification outcomes and check-in.
9. Authentication set: email, Google, recovery and role guards.
10. Integration tests for race, expiry and idempotency scenarios.

## 4. Scope recommendations for a 7-day build

- **Treat the P0 set as tight for one developer.** It fits only with the simplifications in prioritization.md applied without exception. If the team is larger, revisit P1.
- **Build the risky core first.** Seat hold, expiry, payment confirmation and SSE should work end to end for one-way by the end of day 3, before admin screens are polished.
- **Design round trip in from the start.** Model a booking as one or two legs from day one; adding the second leg late forces rework in holds, payment and tickets.
- **Add translation keys from the first screen.** Retrofitting two languages at the end costs more than doing it as each screen is built.
- **Keep admin screens plain.** Use one consistent list-and-form pattern for buses, routes, stations, trips and staff. Seed demo data so the customer flow does not wait on admin screens.
- **Use one timer.** Keep hold and payment on the same deadline; separate timers double the edge cases.
- **Set a P1 cut-off.** Start P1 only once every P0 flow passes its integration tests, suggested end of day 6. Recommended P1 order: PAY-04, CXL-05, ATR-07, MYB-05, ADB-03, CHK-06.
- **Leave P2 for after the demo** unless a day is free.
- **Reserve the last half day** for a scripted demo run covering two browsers competing for a seat, a duplicate callback, a hold expiring and a duplicate scan.
- **Settle the assumptions in README.md before planning.** A2, A5, A6 and A7 affect the most features.
