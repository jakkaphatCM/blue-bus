# 22 — Staff management

Spec: [features/22-staff-management.md](../features/22-staff-management.md)
Last updated: 2026-12-06

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done (PR pending, `feat/staff-assignment-api`) | Presets, home stations, per-trip assignment, minimal staff list, `StaffTripScope` / `CanAccessTrip`, `--preset` on `user:create`. |
| Client | n/a | |
| Backoffice | not started | PR 2, Tasks 6-9 of `.context/plans/2026-12-06-06-staff-assignment.md`. |

## Decisions

Design: `.context/plans/2026-12-06-05-staff-assignment-design.md`.

- 2026-12-06: Reduced scope agreed with the user: presets + home stations + per-trip assignment + minimal staff list. STF-02/03/04/07 (create, edit, deactivate, reset password in the UI) are deferred; staff are still created with the CLI.
- 2026-12-06: Home stations are an addition to the spec. The user asked whether an Admin must assign every day; trips are single dated rows, so assigning per trip would be daily work. A Checker therefore gets home stations (all departures from them) and per-trip assignment is for exceptions. Only departures count: a trip that only arrives at a home station grants nothing, because check-in happens at the origin.
- 2026-12-06: Assignment is done from the staff side, not "on a trip" as STF-06 words it. Feature 20 adds the trip-side view on the same API.
- 2026-12-06: Assignable trip = status `scheduled` or `departed` and departs today (Bangkok) or later; the refusal reasons are `cancelled`, `completed`, `past`, checked in that order on PUT. A cancelled trip assigned earlier stays listed and removable, but is not counted.

## Open items / next steps

- [ ] Backoffice PR 2 (Tasks 6-9 of `.context/plans/2026-12-06-06-staff-assignment.md`).
- [ ] 23: add `staffPreset` to the login/me payload and the Auth.js session; the dashboard lists trips through `StaffTripScope`.
- [ ] 13/24/25: every staff endpoint for a trip calls `CanAccessTrip` after the role check.
- [ ] 20: trip-side staff section; trip cancel does not touch home stations or assignments.
- [ ] 19: deactivating a station does not remove it as a home station.
- [ ] STF-04 (deactivate) must lock the users row and call `SessionRepository.RevokeAllForUser`.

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
