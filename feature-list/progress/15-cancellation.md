# 15 — Cancellation

Spec: [features/15-cancellation.md](../features/15-cancellation.md)
Last updated: 2026-12-06

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, merged (PR #14) | Request, withdraw, unpaid cancel, Admin queue/approve/reject/count, eligibility on every booking read. PR 2 adds `decidedByName` to the review response. |
| Client | done, merged (PR #14) | Cancellation card, request/withdraw/unpaid-cancel dialogs, banners, My Booking tag. |
| Backoffice | done | PR 2 (`feat/backoffice-cancellation-requests`): nav badge, queue `/admin/cancellations` (pending/decided tabs), review page with approve/reject dialogs, 409 back to the queue with the A5 notice, E2E `e2e/cancellation-requests.spec.ts`. |

## Decisions

Design: `.context/plans/2026-12-06-03-cancellation-design.md`, decisions C1-C12 (server decides eligibility, paid booking needs Admin approval, 24h cutoff constant, lapse derived from time, withdraw/rejected-is-final, reasons list, Admin-only decisions, CXL-06 moved to feature 21, pre-payment warning).

## Open items / next steps

- [ ] Features 21 (admin cancel) and 20 (trip cancel) must settle a pending request when they cancel a confirmed booking.
- [ ] The whole-row link on the backoffice queue table relies on `position: relative` on `<tr>`; check once in Safari (older WebKit did not treat `<tr>` as a containing block).
- [ ] `passenger-list.tsx` logs a duplicate-key warning on round trips with equal seat numbers (pre-existing).

## Gotchas

- `SetStatus(cancelled)` now violates `bookings_cancellation_reason_matches_status`: use `MarkCancelled`.
- Any future path that cancels a confirmed booking (feature 21 admin cancel, feature 20 trip cancel) must also settle a pending request in the same transaction, or it stays `pending` in the Admin queue.
- `cancellation.blocked.past_cutoff` is argument-free (error path); `past_cutoffUntil` carries `{deadline}` (card).
- The admin queue carries `serverTime` and `pendingCount` on every item because `engine.Data` has no list meta; the backoffice reads the tab count from `GET .../count`.
- `decidedByName` is null for withdrawn and lapsed requests; the backoffice labels them by status.
- The client note counter counts code points so it agrees with the API's rune count (limit 500).
- The backoffice `components/modal-dialog.tsx` mirrors the client's `features/booking/components/sheet-dialog.tsx` (native `<dialog>`, bottom sheet below lg, busy blocks Esc/backdrop). There is no shared package: change one, change the other.
- Only the Admin review response (`GET /api/v1/admin/cancellation-requests/:id`, and the queue items) carries `decidedByName`; the customer booking view's `cancellation.request` does not, so the client never shows who decided.
- The queue renders both the table (md and up) and the cards (below md) in the DOM and hides one with CSS: E2E and scripts must pick the visible one (`cancellation-row` on desktop, `cancellation-card` on mobile).
- English counts use ICU plurals; `messages.test.ts` compares `{word` placeholders between th and en, so a plural branch must start with `#`, not a word (`{# day}`, never `{in # day}`).
- An area home nav item (`/admin`, `/staff`) is active only on itself (`isActiveNavItem`); a module item also owns its sub-pages.

## Key files

- `apps/blue-bus-api/models/cancellation_request.go`
- `apps/blue-bus-api/internal/usecase/booking_cancel.go`
- `apps/blue-bus-client/src/features/booking/components/cancellation-card.tsx`
- `apps/blue-bus-client/e2e/cancellation.spec.ts`
- `apps/blue-bus-backoffice/src/features/cancellation-requests/components/review-page.tsx`
- `apps/blue-bus-backoffice/e2e/cancellation-requests.spec.ts`
