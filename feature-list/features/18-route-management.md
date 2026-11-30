# Route Management

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| RTE-01 | **Create, edit and list routes.** A route is an origin station and a destination station. | A | P0 | Origin and destination must differ. Duplicate pairs are rejected. Round-trip search needs the reverse route to exist. | STN-01 |
| RTE-02 | **Deactivate or delete route.** | A | P0 | Inactive routes disappear from search and new trips. Delete is allowed only for routes without trips. | RTE-01 |
| RTE-03 | **Intermediate stops.** Ordered stops shown for information. | A, U | P2 | Stops display on trip details. Booking remains origin to destination only. | RTE-01 |
