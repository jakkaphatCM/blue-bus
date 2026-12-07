# 13 — QR verification

Spec: [features/13-qr-verification.md](../features/13-qr-verification.md)
Last updated: 2026-12-07

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, PR #26 | Verify (`POST /staff/trips/:tripId/verify`) and reference lookup (`GET .../lookup`). |
| Client | n/a | Customers never use this screen. |
| Backoffice | done, PR #TBD | Verdict card and manual reference lookup on the Staff trip page. Part 3 adds the camera scanner. |

## Decisions

- 2026-12-07: Verify is read-only and takes no lock; it returns one outcome per ticket and, for `invalid_code`, the outcome only (QR-04). A wrong-trip ticket also returns its real trip (QR-03).
- 2026-12-07: A reference on another trip answers `BOOKING_NOT_FOUND`, the same as an unknown one (QR-05), so lookup never confirms a booking exists elsewhere.
- 2026-12-07: The server never re-checks the QR token at check-in; `method` (`qr`/`manual`) is what the Staff UI says.

## Open items / next steps

- [x] Backoffice verdict card and manual lookup (part 2)
- [ ] Camera scanner, permission handling, HTTPS dev script (part 3, QR-01, QR-06)

## Gotchas

- The lookup always sends `method: manual`; the scan button is deferred to part 3 (the page has no placeholder for it).
- Role and trip-access rules: see the Check-in bullet in CLAUDE.md.

## Key files

- `apps/blue-bus-api/internal/usecase/checkin_rules.go`, `checkin.implem.go`
- `apps/blue-bus-api/internal/repository/checkin.implem.go`
- `apps/blue-bus-api/routers/checkin.router.go`, `internal/handler/checkin.handler.go`
- `apps/blue-bus-api/migrations/000020_*`
