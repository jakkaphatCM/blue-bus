# Security

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| SEC-01 | **Server-side authorization.** Every action checks role and permission. | All | P0 | Direct requests to another role's actions are refused even when the UI hides them. | AUTH-06 |
| SEC-02 | **Resource ownership.** Customers reach only their own holds, bookings, payments and tickets. | U | P0 | Guessing another booking's identifier or reference returns "not found". | AUTH-06 |
| SEC-03 | **Staff access scope.** Limits by assignment and account status. | S | P0 | Unassigned Checkers cannot read a manifest or check in. Deactivated staff are refused on their next request. | STF-05, STF-06 |
| SEC-04 | **Input validation.** All submitted data is validated on the server. | All | P0 | Invalid input returns field-level, localized errors. Malformed requests never cause partial saves. | None |
| SEC-05 | **Passenger data protection.** Expose the minimum needed. | All | P0 | QR codes and SSE events hold no personal data. Staff see name, seat and reference only. | TKT-03, SSE-04 |
| SEC-06 | **Credential and session safety.** | All | P0 | Passwords are never stored or shown in readable form. Reset links are single-use. | AUTH-05 |
| SEC-07 | **Callback authenticity.** Simulated payment callbacks must prove their origin. | System | P0 | An unsigned or wrongly signed callback is rejected and changes nothing. | PAY-07 |
| SEC-08 | **Rate limiting.** Login, password recovery and hold creation. | All | P1 | Repeated attempts are throttled with a clear message. | AUTH-02, HOLD-01 |
