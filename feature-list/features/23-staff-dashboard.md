# Staff Dashboard

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| SDB-01 | **Assigned and upcoming trips.** Today's trips first, then upcoming. | S | P0 | Checkers see assigned trips only; Supervisors see all. Each trip opens its details. | STF-06 |
| SDB-02 | **Check-in summary.** Checked in against total passengers per trip. | S | P0 | Count updates after each check-in. | CHK-04 |
| SDB-03 | **Trip details for staff.** Route, times, bus and trip status. | S | P0 | Read-only. Cancelled trips are labelled and have no check-in action. | SDB-01 |
