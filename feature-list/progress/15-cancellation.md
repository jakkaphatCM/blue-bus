# 15 — Cancellation

Spec: [features/15-cancellation.md](../features/15-cancellation.md)
Last updated: 2026-12-06

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done | Request, withdraw, unpaid cancel, Admin queue/approve/reject/count, eligibility on every booking read. |
| Client | done | Cancellation card, request/withdraw/unpaid-cancel dialogs, banners, My Booking tag. |
| Backoffice | not started | Admin review queue: next PR (tasks 10-13). |

## Decisions

Design: `.context/plans/2026-12-06-03-cancellation-design.md`, decisions C1-C12 (server decides eligibility, paid booking needs Admin approval, 24h cutoff constant, lapse derived from time, withdraw/rejected-is-final, reasons list, Admin-only decisions, CXL-06 moved to feature 21, pre-payment warning).

## Open items / next steps

- [ ] Backoffice review queue (PR 2).
- [ ] Features 21 (admin cancel) and 20 (trip cancel) must settle a pending request when they cancel a confirmed booking.
- [ ] `passenger-list.tsx` logs a duplicate-key warning on round trips with equal seat numbers (pre-existing).

## Gotchas

- `SetStatus(cancelled)` now violates `bookings_cancellation_reason_matches_status`: use `MarkCancelled`.
- Any future path that cancels a confirmed booking (feature 21 admin cancel, feature 20 trip cancel) must also settle a pending request in the same transaction, or it stays `pending` in the Admin queue.
- `cancellation.blocked.past_cutoff` is argument-free (error path); `past_cutoffUntil` carries `{deadline}` (card).
- The admin queue carries `serverTime` and `pendingCount` on every item because `engine.Data` has no list meta; the backoffice reads the tab count from `GET .../count`.
- `decidedByName` is null for withdrawn and lapsed requests; the backoffice labels them by status.
- The client note counter counts code points so it agrees with the API's rune count (limit 500).

## Key files

- `apps/blue-bus-api/models/cancellation_request.go`
- `apps/blue-bus-api/internal/usecase/booking_cancel.go`
- `apps/blue-bus-client/src/features/booking/components/cancellation-card.tsx`
- `apps/blue-bus-client/e2e/cancellation.spec.ts`
