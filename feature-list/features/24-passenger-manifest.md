# Passenger Manifest

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| MAN-01 | **Passenger manifest.** Passenger name, seat, booking reference and check-in status for a trip. | S, A | P0 | Lists confirmed tickets only, sorted by seat. Customer email is not shown. | TKT-01, STF-06 |
| MAN-02 | **Seat information view.** Seat map coloured by empty, booked and checked in. | S | P1 | Selecting a seat shows its passenger. | MAN-01 |
| MAN-03 | **Manifest search.** Find by name, seat or reference. | S | P1 | Results narrow as the staff member types. | MAN-01 |
