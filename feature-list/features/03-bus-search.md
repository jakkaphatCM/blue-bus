# Bus Search

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| SRCH-01 | **Search form.** Origin, destination, departure date, passenger count and trip type (one-way or round-trip). | U | P0 | Origin and destination must differ. Past dates are not selectable. Passenger count is 1 to 6. Only active stations are listed. | STN-01, RTE-01 |
| SRCH-02 | **One-way search results.** List trips matching route and date. | U | P0 | Shows only trips with booking open and departure in the future. Each result shows departure, arrival, duration, bus type, price and seats left. Trips with fewer free seats than passengers are not selectable. | SRCH-01, ATR-01 |
| SRCH-03 | **Empty and error states.** Clear messages when nothing matches or the search fails. | U | P0 | No-result searches show a localized message and keep the form filled. Failed requests offer retry. | SRCH-02 |
| SRCH-04 | **Shareable search state.** Search criteria survive refresh and back navigation. | U | P1 | Refreshing the results page repeats the same search. Back from trip details returns to the same results and filters. | SRCH-02 |

Round-trip search is covered in 06-round-trip-booking.md.
