# Advanced Filters

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| FLT-01 | **Price range filter.** Minimum and maximum price per seat. | U | P0 | Results fall inside the range. Range bounds come from the current result set. | SRCH-02 |
| FLT-02 | **Departure time filter.** Morning, afternoon, evening, night windows. | U | P0 | Only trips departing in the selected windows show. Multiple windows can be combined. | SRCH-02 |
| FLT-03 | **Bus type filter.** Filter by bus type. | U | P0 | Only bus types present in the results are offered. | SRCH-02, BUS-02 |
| FLT-04 | **Available seats filter.** Hide trips without enough seats. | U | P0 | When on, only trips with free seats at or above the passenger count show. | SRCH-02 |
| FLT-05 | **Sorting.** By price or departure time, ascending or descending. | U | P0 | Order changes without a new search. Default is earliest departure. | SRCH-02 |
| FLT-06 | **Combine and reset filters.** Filters work together and clear in one action. | U | P0 | Filters apply together with AND logic. Zero-match state offers "Clear filters". In round-trip, filters apply per leg. | FLT-01 to FLT-05 |

Operator filter: not built. The system has a single operator (assumption A9 in README.md).

Simplified approach: filters and sorting act on the already-loaded result set for the chosen date.
