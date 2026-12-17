# 12 — E-ticket

Spec: [features/12-e-ticket.md](../features/12-e-ticket.md)
Last updated: 2026-12-17

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, merged (PR #12) | `qrToken` on every ticket in `GET /bookings/{id}`, `ticketqr` signer/verifier, `GET /bookings/{id}/tickets.pdf`. Unit and integration tests pass; live check of th/en 200 with the three headers, `lang=fr` 400, another customer 404, and a Thai page rendered and compared with the mockup. |
| Client | done, merged (PR #12) | `/bookings/{id}/tickets` (pager, live band, QR, counter), PDF download, link from the booking page's tickets card. `payment.spec.ts` extended (QR, `1 / 2`, first seat, download `bluebus-<reference>.pdf`); `pnpm e2e` 13/13 passed on 2026-12-05. Return-leg card and grouped aside checked with a route-mocked second leg, because round-trip booking (feature 06) is not built yet. Browser checks at 390px, 1280px and 2560px: QR decodes to the API token, pager buttons/arrow keys/swipe, 60-character name wraps, cancelled ticket greyed with no QR (via a temporary DB edit, reverted), en locale, reduced motion, 3 rapid download clicks make 1 request. |
| Backoffice | Admin PDF button: feature 21, done | On the admin booking page. |

## Decisions

Design: `.context/plans/2026-12-05-01-e-ticket-design.md`.

- E1: the PDF is rendered on every download, nothing stored. Feature 26 now exists but covers bus images only (scope A, 2026-12-14), so this still holds.
- E2: `tdewolff/canvas` with text drawn as glyph outlines — `go-pdf/fpdf` loses Thai stacked marks, and canvas's own PDF writer ignores glyph offsets. Cost: PDF text cannot be selected or copied.
- E3: one ticket at a time with a pager and counter, opening on the first ticket of the earliest leg that has not departed (all departed: the first ticket).
- E4: a `valid` ticket shows a ticking clock and a moving band so a screenshot is obvious; `cancelled` is greyed with no QR; `used` keeps its QR without the band; `expired` has no QR. The band stops under reduced motion, the clock keeps ticking.
- E5: no offline storage — a saved ticket can go stale after a cancellation; the PDF is the offline fallback and the page says so.
- E6: the API signs a `qrToken` per ticket on each booking read and the client draws the QR; the API draws its own QR in the PDF. Nothing is stored.
- 2026-12-05 (ruling): ticket page says "ใช้ได้/ยกเลิก" (matches the PDF and the mockup); the booking page's ticket list keeps "ใช้งานได้/ยกเลิกแล้ว" (feature 11, matches the mockup). A small copy inconsistency, both as designed.
- 2026-12-05 (ruling): `go.mod` moved from Go 1.25.0 to 1.26.0 because the latest canvas requires it.
- 2026-12-09 (design `.context/plans/2026-12-08-04-round-trip-as-two-bookings-design.md`, plan `.context/plans/2026-12-08-05-round-trip-as-two-bookings.md` (Decisions 1–10), frames `.context/mockups/round-trip-two-bookings/frames.html` O1–O11): a booking has one trip, so a round trip's tickets sit on two bookings (TKT-01: 2 passengers → 2 tickets on each of 2 bookings). Decision 8: the PDF header, the ticket page and the booking page carry no leg label ("ขาไป / ขากลับ"). `tickets[].legIndex` stays on the wire and is always 0 (Decision 2). E3's "earliest leg" is now simply the booking's trip.

## Open items / next steps

- [x] Accepted (2026-12-17): TKT-05 PDF storage and presigned links stay out (2026-12-14, scope A of feature 26, user decision). Feature 26 shipped object storage for bus images only; the PDF is still rendered on every download (E1), because the user scoped feature 26 to bus images (a stored PDF would also go stale after a cancellation, E5). Revisit if rendering load or shareable links become a real need.
- [x] TKT-06 state changes (verified 2026-12-17): every cancel path sets `cancelled` through `cancelConfirmedLocked` (booking cancel, admin cancel, trip cancel) and check-in sets `used`. Nothing writes `expired`; the spec does not ask for it.
- [x] Verification endpoint (scan): built in feature 13 (`checkInUsecase.Verify` calls `ticketqr.Verify` then reads the ticket). Verified 2026-12-17.
- [x] Backoffice PDF button for Admin: feature 21 (2026-12-11).
- [ ] Minor, deferred from reviews: `fitPage` silently returns the smallest layout when nothing fits; the PDF `statusLabel` falls back to the raw enum for an unknown status; the download card variant ignores `hint={false}`; focus drops to the body at the pager ends (disabled buttons); once, the pager stopped mid-snap after a full-page screenshot during smooth scroll (not reproduced).

## Gotchas

- `go-pdf/fpdf` fails on Thai stacked marks ("ที่นั่ง" becomes "ทีนั่ง"); canvas's PDF writer drops glyph X/Y offsets, so text must be drawn as outlines (`Text.RenderTo`). Import only canvas's `renderers/pdf`, not the `renderers` umbrella: that keeps out the SVG/raster renderers, but canvas core still links TeX (star-tex), fpdf, goldmark, fonts and xgb (binary about +9.5 MB).
- The PDF download uses axios `responseType: "blob"`, so a JSON error body (`TICKETS_NOT_AVAILABLE`, 404) arrives as a `Blob`; `pdfErrorFrom` parses it. Without it every failure reads generic.
- The app's QueryClient has `refetchOnWindowFocus: false`; the ticket page passes `refetchOnFocus` to `useBooking` so a ticket cancelled elsewhere shows when the tab regains focus. The booking page does not.
- The ticket page renders two download buttons (inline for mobile, card for desktop), one hidden by CSS and both sharing one single-flight download state; E2E must target the visible one.
- The API refuses to start without `TICKET_QR_SECRET` (at least 32 bytes, placeholder refused). Add it to `apps/blue-bus-api/.env` and restart `go run`; both E2E stacks set it in `e2e/env.ts`.
- `.playwright-mcp/` is not git-ignored; never stage it.

## Key files

- `apps/blue-bus-api/shared/utils/ticketqr/`
- `apps/blue-bus-api/internal/ticketpdf/`
- `apps/blue-bus-client/src/features/booking/components/tickets-page.tsx`
- `apps/blue-bus-client/e2e/payment.spec.ts`
