# Seat Reservation

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| HOLD-01 | **Create seat hold.** Temporarily reserve all selected seats on Continue. | U | P0 | All seats are held for 10 minutes or none are. The hold belongs to the signed-in user. | SEAT-02, AUTH-02 |
| HOLD-02 | **Duplicate reservation prevention.** Handle concurrent attempts on the same seat. | U | P0 | When two users request the same seat at once, exactly one succeeds. The other sees which seats were taken and a refreshed map. | HOLD-01 |
| HOLD-03 | **Countdown timer.** Remaining hold time shown through checkout. | U | P0 | Timer derives from the server expiry time. It survives refresh and matches across tabs. | HOLD-01 |
| HOLD-04 | **Hold expiration and automatic release.** Unpaid holds free their seats. | U | P0 | At expiry the seats are bookable by others immediately, even if the cleanup job has not run. The holder is told and returned to seat selection. | HOLD-01 |
| HOLD-05 | **Release on change.** Going back or reselecting replaces the earlier hold. | U | P0 | Old seats are released as soon as the user changes selection or abandons explicitly. | HOLD-01 |
| HOLD-06 | **Hold limits.** One active hold per user per trip; at most 6 seats. | U | P1 | A second hold on the same trip replaces the first. Requests above the limit are rejected. | HOLD-01 |
| HOLD-07 | **Round-trip hold.** Both legs held under one deadline. | U | P0 | If the return leg cannot be held, the outbound hold is released and the user is told which leg failed. | HOLD-01, RT-03 |
| HOLD-08 | **Resume active hold.** Return to checkout while the hold is alive. | U | P1 | A user who navigated away sees their live hold and can continue with the correct remaining time. | HOLD-03 |

Technical acceptance criteria for concurrency and expiry: see cross-cutting/technical-features.md (TECH-03, TECH-04, TECH-08, TECH-09).
