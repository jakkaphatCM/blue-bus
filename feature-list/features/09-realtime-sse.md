# Real-time SSE

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| SSE-01 | **Live seat status stream.** Seat maps update when seats are held, released, booked, blocked or freed. | U | P0 | A change by one user appears on other open maps of that trip within 2 seconds, without reload. | SEAT-01, HOLD-01 |
| SSE-02 | **Reconnect and resync.** Recover from dropped connections. | U | P0 | Connection retries automatically. After reconnect the map reloads a full snapshot. A "reconnecting" indicator shows while offline. | SSE-01, SEAT-03 |
| SSE-03 | **Selection conflict notice.** A seat the user picked but has not held gets taken. | U | P0 | The seat is deselected and a message names it. | SSE-01 |
| SSE-04 | **Stream data scope.** The stream carries seat status only. | U | P1 | No passenger or account data appears in events. The connection closes when the user leaves the page. | SSE-01 |
| SSE-05 | **Degraded mode.** Booking still works if the stream is unavailable. | U | P1 | After repeated failures the map refreshes periodically. The hold request remains the final authority on availability. | SSE-02 |
