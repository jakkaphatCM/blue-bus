# 13 — QR verification

Spec: [features/13-qr-verification.md](../features/13-qr-verification.md)
Last updated: 2026-12-07

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, PR #26 | Verify (`POST /staff/trips/:tripId/verify`) and reference lookup (`GET .../lookup`). |
| Client | n/a | Customers never use this screen. |
| Backoffice | done, PR #27; camera scanner (part 3) PR #TBD | Verdict card and manual reference lookup on the Staff trip page. Part 3: camera scan at `/staff/trips/[tripId]/scan` (QR-01). Phone check: pending. |

## Decisions

- 2026-12-07: Verify is read-only and takes no lock; it returns one outcome per ticket and, for `invalid_code`, the outcome only (QR-04). A wrong-trip ticket also returns its real trip (QR-03).
- 2026-12-07: A reference on another trip answers `BOOKING_NOT_FOUND`, the same as an unknown one (QR-05), so lookup never confirms a booking exists elsewhere.
- 2026-12-07: The server never re-checks the QR token at check-in; `method` (`qr`/`manual`) is what the Staff UI says.
- 2026-12-07: The scanner uses the native `BarcodeDetector` where it reads `qr_code`, else the `barcode-detector` wasm ponyfill (iOS Safari). The `.wasm` is self-hosted under `public/vendor/zxing/` (gitignored, copied by `scripts/copy-zxing-wasm.mjs` on postinstall/dev/build; a unit test pins its SHA-256 to the library's), so boarding does not depend on jsDelivr.
- 2026-12-07: Phones need HTTPS for the camera, so `pnpm dev:https` serves the backoffice on the LAN IP with a same-origin API proxy (see CLAUDE.md, Frontends).

## Open items / next steps

- [x] Backoffice verdict card and manual lookup (part 2)
- [x] Camera scanner, permission handling, HTTPS dev script (part 3, QR-01, QR-06)
- [ ] Phone check: pending. Not yet confirmed on a real iPhone or Android (the user will test with `pnpm dev:https`).
- [ ] The camera path has unit tests only, no E2E; the screenshots used Chromium's fake camera with a stubbed `BarcodeDetector`.

## Gotchas

- The lookup sends `method: manual`; the scanner sends `qr`. The ponyfill's `.wasm` must exist in `public/vendor/zxing/` (run `pnpm install` or `pnpm dev`), else iOS Safari cannot scan.
- Role and trip-access rules: see the Check-in bullet in CLAUDE.md.

## Key files

- `apps/blue-bus-api/internal/usecase/checkin_rules.go`, `checkin.implem.go`
- `apps/blue-bus-api/internal/repository/checkin.implem.go`
- `apps/blue-bus-api/routers/checkin.router.go`, `internal/handler/checkin.handler.go`
- `apps/blue-bus-api/migrations/000020_*`
