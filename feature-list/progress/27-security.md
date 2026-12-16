# 27 — Security

Spec: [features/27-security.md](../features/27-security.md)
Last updated: 2026-12-16

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done | Most of SEC-01..08 had already been built by the features they depend on. A 2026-12-16 audit compared each acceptance criterion with the code. Branch `fix/security-audit-gaps` closes the gaps it found (see Decisions) and adds `routers/security_integration_test.go`, which checks over HTTP the criteria that until then were tested only in the usecase. Merged as PR #58. |
| Client | n/a | The API enforces every SEC item. `RATE_LIMITED` was already mapped in feature 01. |
| Backoffice | done | The check-in types drop `bookingId`, which the API no longer sends to Staff. No UI change: `VerdictCard` already hides empty fields. |

## Audit verdicts (2026-12-16)

| ID | Verdict | Proved by |
| --- | --- | --- |
| SEC-01 | met | **Role probes:** every `*_Roles` / `*_RequiresCustomer` router test. **Role change mid-session:** `TestSecurity_RoleChangeAppliesToNextRequest`. |
| SEC-02 | met | **Unowned answers like unknown:** `TestSecurity_OthersResourcesAnswerLikeUnknown`, which covers 8 customer routes with ID params and checks that the same body comes back. **Booking reference:** the same test shows a reference is never accepted as an ID. **Foreign `replaceOrderId`:** `TestSecurity_ReplaceOrderIDOfOtherCustomerIgnored`. |
| SEC-03 | met (fixed) | `TestCheckInRoutes_CheckerWithoutCoverage`, `TestStaffDeactivate_EndsOpenSession`, and the new `TestCheckInVerify_WrongTripOutsideScopeRevealsNothing`. |
| SEC-04 | met (fixed) | `TestFromBinding_WrongTypeNamesItsField`, `TestSecurity_MalformedBodyWritesNothing`. |
| SEC-05 | met (fixed) | **QR:** the exact token shape in `ticketqr` `TestSignVerify` allows only the ID and the signature. **SSE:** frames are compared exactly in `TestSeatStream_EndToEndFromDatabase`. **Staff:** `TestCheckInRoutes_SupervisorFlow` pins the exact field set of verify, lookup, manifest row and history (`assertKeys`). |
| SEC-06 | met | `TestResetPassword_TokenIsSingleUse` with its concurrent variants. `TestFlow_RegisterMeRefreshLogout` shows no hash is returned. Reuse detection: `TestRefresh_ReuseAfterGraceRevokesSession` / `...WithinGraceKeepsSession`, `TestSessionRepo_RevokeReused`, `TestSecurity_RefreshTokenReuseEndsSession`. |
| SEC-07 | met | `TestPaymentRoutes_CallbackRejectsBadSignature`. `TestSecurity_CallbackStaleOrForeignSignatureChangesNothing` adds stale, future and foreign-secret signatures and an oversized body (413). |
| SEC-08 | met | `TestSecurity_{Login,Register,ResetRequest,Hold}RateLimitedOverHTTP`: each gets 429 with `Retry-After`. |

## Decisions

- 2026-12-16: **`Verify` scope.** A `wrong_trip` verdict for a ticket whose trip the Staff member does not cover carries only `outcome`: no passenger, booking or `realTrip`. This matches `Lookup`, which answers `BOOKING_NOT_FOUND` for a reference on another trip. The full verdict still comes back when the Staff member covers that trip. Admins never reach `Verify`. Rejected: answering `invalid_code`, because that would tell the checker the QR is fake when it is a real ticket.
- 2026-12-16: **Field error for a wrong JSON type.** A value of the wrong JSON type now answers `VALIDATION_FAILED` with `INVALID_VALUE` on the innermost JSON field name, the same name style a validator error uses (`response.FromBinding`). Malformed JSON, an empty body or a body that is not an object stay `BAD_REQUEST`, because there is no field to name.
- 2026-12-16: **`bookingId` removed from Staff responses.** The verify, lookup and manifest responses no longer carry it. Staff had no route that takes it, so they never needed it. `bookingStatus` and `paymentStatus` stay because they explain the verdict.
- 2026-12-16: **Register rate limit.** `POST /auth/register` allows 5 valid requests per normalized email per hour (`RegisterLimit`). The check runs after validation and before the argon2 hash, so a burst on one email cannot keep the API hashing, and a customer's own typos never use up the budget. The key is the email, as for login and reset requests: the client registers through Auth.js on the Next server, so the API never sees the customer's IP. Limitation: this does not stop someone from trying many different emails, which needs a per-IP limit (see CLAUDE.md "Rate limiting").
- 2026-12-16: **Refresh-token reuse detection (reverses feature 01's D19).**
  - A session is one token family. Migration 000026 adds `previous_refresh_token_hash` and `rotated_at`, and only the last rotated-out token is remembered.
  - If that token is presented more than `RefreshReuseGrace` (1 min) after the rotation, its session alone is revoked and a warning is logged.
  - Within the grace it is only refused. Two refreshes from one browser can still race when the browser's requests reach different server instances, and the frontends' single-flight runs in one process only.
  - Older tokens are refused like unknown ones. Remembering the whole chain would add a table and catch only a theft that the user has already rotated past twice.
  - Rejected: revoking every session of the user. A theft lives in one family, so revoking the others would only sign out the user's other devices.
  - Users see no difference: a refused refresh already ends the session in both frontends.
- 2026-12-16: **Accepted, not changed:**
  - Register still answers `EMAIL_TAKEN`, so it reveals whether an account exists. The client needs the message.
  - Unknown JSON fields are ignored.
  - A body over the global 1 MiB cap answers 400 instead of 413. The payment callback has its own 413.
  - In the check-in and trip-status usecases, only `staff` is scope-checked. The router's `RequireRoles` keeps out every other role.
  - The limiter lives in one process and has no per-IP key (see CLAUDE.md "Rate limiting").

## Open items / next steps

- [x] PR #58 (`fix/security-audit-gaps`) merged.
- [ ] Optional, as the user decides: a per-IP limit once trusted proxies forward the client's address.
- [x] `task migrate:up` run on the local dev DB (migration 000026). Other checkouts need it too; the E2E stacks migrate on their own.

## Key files

- `routers/security_integration_test.go`: SEC acceptance criteria tested over HTTP
- `internal/usecase/checkin.implem.go` `Verify`: the out-of-scope `wrong_trip` answer
- `shared/response/error.go` `FromBinding`
