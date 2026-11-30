# Station Management

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| STN-01 | **Create and edit station.** Name, province or city, address. | A | P0 | Name is required and unique. Address shows on trip details and tickets. | None |
| STN-02 | **Station list and search.** | A | P0 | List searches by name and filters by status. | STN-01 |
| STN-03 | **Deactivate or delete station.** | A | P0 | Deactivation is blocked while the station is on an active route, with the routes listed. Inactive stations are hidden from search. | STN-01, RTE-01 |
