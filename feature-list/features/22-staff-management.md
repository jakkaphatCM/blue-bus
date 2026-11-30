# Staff Management

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| STF-01 | **Staff list.** Name, email, permission preset and status. | A | P0 | Filter by active or inactive. | AUTH-06 |
| STF-02 | **Create staff account.** Admin sets name, email and an initial password. | A | P0 | Duplicate email is rejected. Account gets the Staff role and can log in immediately. | AUTH-02 |
| STF-03 | **Edit staff account.** | A | P0 | Name, phone and preset can change. Role cannot be raised to Admin here. | STF-02 |
| STF-04 | **Activate and deactivate staff.** | A | P0 | Deactivated staff lose access at once, including open sessions. Their check-in history is kept. | STF-02, SEC-03 |
| STF-05 | **Permission presets.** Checker (assigned trips only) or Supervisor (all trips). | A | P0 | A Checker cannot open or check in on an unassigned trip. A preset change applies on the next request. | AUTH-06 |
| STF-06 | **Assign staff to trips.** Add and remove staff on a trip. | A | P0 | Assigned trips appear on the staff dashboard. Removal revokes access to that trip's manifest. Inactive staff cannot be assigned. | ATR-01, STF-02 |
| STF-07 | **Reset staff password.** Admin sets a new temporary password. | A | P1 | Old password stops working and open sessions end. | STF-02 |

Simplified approach: two fixed presets plus trip assignment instead of a granular permission matrix.
