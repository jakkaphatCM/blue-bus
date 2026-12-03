# Seat Selection

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| SEAT-01 | **Seat layout visualization.** Seat map drawn from the bus layout with a legend. | U | P0 | Seats show as available, held, booked, blocked or selected. Seat numbers match the admin layout. | BUS-03 |
| SEAT-02 | **Multi-seat selection.** Select and deselect 1 to 6 seats (the booking maximum, README A4); the number selected is the passenger count. | U | P0 | Unavailable seats cannot be selected. Continue is disabled until at least one seat is selected. | SEAT-01 |
| SEAT-03 | **Availability snapshot.** Fresh seat status from the server when the map opens. | U | P0 | Map never renders from cached results. Expired holds already show as available. | HOLD-04 |
| SEAT-04 | **Mobile seat map.** Usable on small screens. | U | P1 | Seats are tappable without zoom on a 360 px wide screen. | SEAT-01 |
