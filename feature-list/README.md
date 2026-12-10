# Bus Ticket Booking Web App: Feature List (7-Day Scope)

Source of truth for implementation planning. Each module has its own file under features/. Topics that span modules live under cross-cutting/.

## Project Scope Summary

**Project objective.** Deliver a portfolio-grade, single-operator bus ticket booking web application. It covers the full lifecycle from trip search to passenger check-in and demonstrates real booking-system engineering: concurrency, holds, idempotency, real-time updates and secure tickets.

**System scope.**

- One bus company, one platform administrator. No multi-operator marketplace.
- Web application only, responsive for desktop and mobile browsers.
- Payment is simulated. No real money moves, including refunds.
- Customers must be signed in to book. Guest booking is out of scope.

**User roles.**

| Role | Purpose |
| --- | --- |
| User (Customer) | Searches trips, holds seats, books, pays (simulated), receives e-tickets, manages own bookings |
| Admin | Manages buses, routes, stations, trips, bookings and staff; views dashboard |
| Staff | Views assigned trips and manifests, verifies tickets, checks passengers in |

**Main booking lifecycle.** Search trips → Select seats → Hold seats → Enter passenger details → Create booking → Simulated payment → E-ticket issued → Staff verifies ticket → Passenger checked in.

**Key technical requirements.**

- Real-time seat availability over SSE, including reconnection behavior.
- Race-condition-free seat reservation with atomic, transactional operations.
- Seat holds that expire correctly even when cleanup jobs are late.
- Idempotent payment confirmation and duplicate-callback handling.
- Object storage with presigned URLs for bus images and ticket PDFs.
- Signed QR tickets, role-based authorization and validated inputs and uploads.

## Working Assumptions

Proposed values. Confirm before planning.

| # | Assumption | Proposed value |
| --- | --- | --- |
| A1 | Team size | One developer; scope recommendations assume this |
| A2 | Seat hold duration | 10 minutes, covering passenger details and payment |
| A3 | Payment timeout | Same deadline as the seat hold |
| A4 | Max passengers per booking | 6 |
| A5 | Cancellation cutoff | Requests are accepted until 1 day (24 hours) before the booking's trip departs; an Admin approves them (CXL-01) |
| A6 | Check-in window | Opens 2 hours before departure, closes when the trip is marked Departed |
| A7 | Ticket granularity | One ticket per passenger per booking (a booking covers one trip) |
| A8 | Currency and timezone | THB only; all times shown in Asia/Bangkok |
| A9 | Operator filter | Not applicable in a single-operator system; not built |
| A10 | Google sign-in | Customers only; Staff and Admin use email and password |
| A11 | Thai date display | Buddhist Era year in Thai locale |

## Role and Permission Overview

| Feature / Module | User | Admin | Staff |
| --- | --- | --- | --- |
| Registration, login, logout, password recovery | Full access | Limited access (no self-registration) | Limited access (account created by Admin) |
| Google OAuth | Full access | No access | No access |
| Own profile | Full access | Full access | Full access |
| Search, filters, trip details | Full access | Full access | Read-only |
| Seat selection and seat hold | Full access (own holds) | No access | No access |
| Booking and simulated payment | Full access (own bookings) | No access | No access |
| E-ticket view and PDF | Limited access (own tickets) | Read-only (any booking) | Read-only (ticket data on assigned trips, no PDF) |
| My Booking | Full access (own) | No access | No access |
| Cancellation | Limited access (own, within rules) | Full access | No access |
| Admin dashboard | No access | Full access | No access |
| Bus, route, station management | No access | Full access | No access |
| Trip management | No access | Full access | Read-only (assigned trips) |
| Booking management | No access | Full access | No access |
| Staff management | No access | Full access | No access |
| Staff dashboard | No access | No access | Full access |
| Passenger manifest | No access | Read-only (any trip) | Limited access (assigned trips) |
| QR verification and check-in | No access | No access | Limited access (assigned trips; Supervisor preset: all trips) |
| File upload (bus images) | No access | Full access | No access |
| Language switching | Full access | Full access | Full access |

## Conventions

- Role key: U = User, A = Admin, S = Staff.
- Priority: P0 = critical for the MVP, P1 = important and in scope if time permits, P2 = optional.
- "Depends on" lists feature IDs from any module file.

## Feature Modules

| # | Module | ID prefix | File |
| --- | --- | --- | --- |
| 1 | Authentication | AUTH | [features/01-authentication.md](features/01-authentication.md) |
| 2 | User Profile | PROF | [features/02-user-profile.md](features/02-user-profile.md) |
| 3 | Bus Search | SRCH | [features/03-bus-search.md](features/03-bus-search.md) |
| 4 | Trip Details | TDET | [features/04-trip-details.md](features/04-trip-details.md) |
| 5 | Advanced Filters | FLT | [features/05-advanced-filters.md](features/05-advanced-filters.md) |
| 6 | Round-trip Booking | RT | [features/06-round-trip-booking.md](features/06-round-trip-booking.md) |
| 7 | Seat Selection | SEAT | [features/07-seat-selection.md](features/07-seat-selection.md) |
| 8 | Seat Reservation | HOLD | [features/08-seat-reservation.md](features/08-seat-reservation.md) |
| 9 | Real-time SSE | SSE | [features/09-realtime-sse.md](features/09-realtime-sse.md) |
| 10 | Booking | BKG | [features/10-booking.md](features/10-booking.md) |
| 11 | Payment Simulation | PAY | [features/11-payment-simulation.md](features/11-payment-simulation.md) |
| 12 | E-Ticket | TKT | [features/12-e-ticket.md](features/12-e-ticket.md) |
| 13 | QR Verification | QR | [features/13-qr-verification.md](features/13-qr-verification.md) |
| 14 | My Booking | MYB | [features/14-my-booking.md](features/14-my-booking.md) |
| 15 | Cancellation | CXL | [features/15-cancellation.md](features/15-cancellation.md) |
| 16 | Admin Dashboard | ADB | [features/16-admin-dashboard.md](features/16-admin-dashboard.md) |
| 17 | Bus Management | BUS | [features/17-bus-management.md](features/17-bus-management.md) |
| 18 | Route Management | RTE | [features/18-route-management.md](features/18-route-management.md) |
| 19 | Station Management | STN | [features/19-station-management.md](features/19-station-management.md) |
| 20 | Trip Management | ATR | [features/20-trip-management.md](features/20-trip-management.md) |
| 21 | Booking Management | ABK | [features/21-booking-management.md](features/21-booking-management.md) |
| 22 | Staff Management | STF | [features/22-staff-management.md](features/22-staff-management.md) |
| 23 | Staff Dashboard | SDB | [features/23-staff-dashboard.md](features/23-staff-dashboard.md) |
| 24 | Passenger Manifest | MAN | [features/24-passenger-manifest.md](features/24-passenger-manifest.md) |
| 25 | Check-in | CHK | [features/25-check-in.md](features/25-check-in.md) |
| 26 | Object Storage | OBJ | [features/26-object-storage.md](features/26-object-storage.md) |
| 27 | Security | SEC | [features/27-security.md](features/27-security.md) |
| 28 | Localization | L10N | [features/28-localization.md](features/28-localization.md) |

## Cross-cutting Documents

| Topic | File |
| --- | --- |
| Feature prioritization and simplified approaches | [cross-cutting/prioritization.md](cross-cutting/prioritization.md) |
| User flows (15 flows with edge cases) | [cross-cutting/user-flows.md](cross-cutting/user-flows.md) |
| Booking lifecycle and status transitions | [cross-cutting/booking-lifecycle.md](cross-cutting/booking-lifecycle.md) |
| Technical features and acceptance criteria | [cross-cutting/technical-features.md](cross-cutting/technical-features.md) |
| Future enhancements (out of scope) | [cross-cutting/future-enhancements.md](cross-cutting/future-enhancements.md) |
| MVP checklist, risks, time sinks, scope recommendations | [cross-cutting/mvp-summary.md](cross-cutting/mvp-summary.md) |
