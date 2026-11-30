# Trip Details

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| TDET-01 | **Trip details view.** Route, stations with addresses, times, duration, bus type, bus images, price and seats left. | U | P0 | All fields match admin data. Price shows in THB. A "Select seats" action is present when the trip is bookable. | SRCH-02, BUS-04 |
| TDET-02 | **Unavailable trip handling.** Closed, cancelled, departed or full trips. | U | P0 | Trip shows its status and has no booking action. A direct link to such a trip never leads to seat selection. | TDET-01, ATR-04 |
