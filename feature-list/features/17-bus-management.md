# Bus Management

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| BUS-01 | **Bus list and details.** Browse buses with type, capacity and status. | A | P0 | List can be filtered by status and type. | None |
| BUS-02 | **Create and edit bus.** Name or plate number, bus type from a fixed list, status. | A | P0 | Plate number is unique. Required fields are validated. | None |
| BUS-03 | **Seat layout.** Choose a layout template and row count; seats and capacity are generated. | A | P0 | Preview shows numbered seats. Capacity equals seat count. Layout cannot change once the bus has a trip with bookings. | BUS-02 |
| BUS-04 | **Bus images.** Upload up to 3 images per bus. | A | P0 | Images appear on trip details. Images can be removed and replaced. | OBJ-01, OBJ-03 |
| BUS-05 | **Deactivate or delete bus.** Retire a bus safely. | A | P0 | Inactive buses cannot be assigned to new trips; existing trips are unaffected. Delete is allowed only for buses never used on a trip. | BUS-02 |

Simplified approach: layout templates plus a row count instead of a free-form seat editor.
