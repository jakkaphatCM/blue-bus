# 22 — Staff management

Spec: [features/22-staff-management.md](../features/22-staff-management.md)
Last updated: 2026-12-17

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, merged (PR #17); account routes in PR #38 | Presets, home stations, per-trip assignment, minimal staff list, `StaffTripScope` / `CanAccessTrip`, `--preset` on `user:create`. |
| Client | n/a | |
| Backoffice | done, merged (PR #18); account management in PR #38 | Staff list `/admin/staff`, staff page `/admin/staff/[staffId]` (preset, home stations, trips). Browser checks done at 1280 and 390 against S1-S10. Two E2E specs (`e2e/staff-assignment.spec.ts`, `e2e/staff-accounts.spec.ts`). |

## Decisions

Design: `.context/plans/2026-12-06-05-staff-assignment-design.md`.

- 2026-12-06: Reduced scope agreed with the user: presets + home stations + per-trip assignment + minimal staff list. STF-02/03/04/07 (create, edit, deactivate, reset password in the UI) were deferred here and are done on 2026-12-10 (below); the CLI still works.
- 2026-12-06: Home stations are an addition to the spec. The user asked whether an Admin must assign every day; trips are single dated rows, so assigning per trip would be daily work. A Checker therefore gets home stations (all departures from them) and per-trip assignment is for exceptions. Only departures count: a trip that only arrives at a home station grants nothing, because check-in happens at the origin.
- 2026-12-07 (backoffice): "+ เพิ่มสถานี" became "แก้ไขสถานี" at the user's request (the old picker's checkbox was decoration and only a per-row "เพิ่ม" button worked). The dialog lists the stations as real checkboxes (a whole row toggles), ticked = home station; ticking adds and unticking removes, nothing is written until "บันทึก", which applies removals then additions one call at a time and closes. Rows show "จะเพิ่ม"/"จะถอน", and a removal shows what it costs in place of the old confirm dialog; the chips' ✕ with its confirmation stays. A failure keeps it open with only the unapplied changes left.
- 2026-12-07 (backoffice): The assign-trip dialog picks its day from the shared calendar (`components/date-picker.tsx`, `min` = today, earlier days struck through) instead of the native date input, and filters the loaded day by origin and destination province (dropdowns; the destinations follow the chosen origin) besides the text search. Client-side over the day's list, no API change.
- 2026-12-10: STF-02/03/04/07 done (design `.context/plans/2026-12-10-07-staff-accounts-design.md`). Admin routes `POST /admin/staff`, `PATCH /admin/staff/:id` (name, preset), `POST :id/deactivate|activate|password`, all for role `staff` only (anything else is `STAFF_NOT_FOUND`).
- 2026-12-10: The Admin sets the password (typed or generated, 3 groups of 4 like `Kp7q-mZ4z-Tw9X`); no invite or reset mail on create. The password is shown once in a panel kept in a one-shot in-memory store (never in a URL or storage, and never in the TanStack query cache; the mutation variables of the two password calls sit in the MutationCache only while their dialog is mounted, and `gcTime: 0` drops them on unmount), so a reload drops it.
- 2026-12-10: Deactivate writes `status = inactive` and runs `RevokeAllForUser` in one transaction under the staff user's `users` row lock. Activate restores access with the old password. Setting a password also invalidates unused reset tokens and clears the login rate-limit block.
- 2026-12-10: `EMAIL_TAKEN` (409, no `fields[]`) is mapped onto the email field by the create dialog. Phone stays a non-goal.
- 2026-12-06: Assignment is done from the staff side, not "on a trip" as STF-06 words it. Feature 20 adds the trip-side view on the same API.
- 2026-12-06: Assignable trip = status `scheduled` or `departed` and departs today (Bangkok) or later; the refusal reasons are `cancelled`, `completed`, `past`, checked in that order on PUT. A cancelled trip assigned earlier stays listed and removable, but is not counted.

## Open items / next steps

- [ ] Accepted backoffice gaps (frontend-review found no blocking items): focus lands on body after a remove/add; "เสร็จสิ้น" closes while a row is pending; success `role="status"` is inserted together with its content; `aria-live` wraps whole lists; hard-coded hex colours in staff components; the component test uses `renderToStaticMarkup` (Testing Library is installed now); the list page mounts both table and cards; the date input is the native `<input type="date">`; station chip remove button is 32px, below the touch token.
- [x] 23 (verified 2026-12-17): the dashboard lists trips through `StaffTripScope` (`ListForStaff`). `staffPreset` stays out of the login/me payload and the session on purpose (progress 20, 2026-12-07): the API scopes every list.
- [x] 13/24/25: every staff endpoint for a trip calls `CanAccessTrip` after the role check (`tripFor` in check-in, `SetStatus` in trip ops). Verified 2026-12-17.
- [x] 20: trip-side staff section (`trip-staff-box.tsx`); trip cancel does not touch home stations or assignments (only delete removes assignments). Verified 2026-12-17.
- [x] 19: deactivating a station does not remove it as a home station (only `RemoveHomeStation` deletes one). Verified 2026-12-17.
- [x] STF-04 locks the users row and calls `SessionRepository.RevokeAllForUser` in the deactivate transaction (2026-12-10).

## Gotchas

- `users_staff_preset_matches_role`: any raw SQL that flips a user to role `staff` must also set `staff_preset` (`userRepository.Create` defaults it to `checker`).
- Trip and station status are read without a lock when assigning (trips are outside the seat lock order), so the "assignable" check can race a trip cancel.
- The OpenAPI JSON is served at `/docs/openapi.json` (Scalar UI at `/api/docs`).

## Key files

- `apps/blue-bus-api/migrations/000016_create_staff_access.up.sql`
- `apps/blue-bus-api/internal/repository/staff_access.repository.go` (`StaffTripScope`, `CanAccessTrip`)
- `apps/blue-bus-api/internal/usecase/staff_admin.implem.go`
- `apps/blue-bus-api/routers/staff_admin.router.go`
- `apps/blue-bus-api/cmd/app/create_user.go`
