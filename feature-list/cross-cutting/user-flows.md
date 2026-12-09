# User Flows

## 1. Register and Login

1. Visitor opens Register and enters name, email and password.
2. System validates and creates a Customer account, then signs the user in.
3. Returning user opens Login and enters email and password.
4. System signs the user in and lands them on the home page for their role.

Edge cases: duplicate email; weak password; wrong credentials (generic error); deactivated account; a visitor sent to login from seat selection returns to the same trip after signing in.

## 2. Google OAuth

1. User selects "Continue with Google" and consents at Google.
2. System receives the verified email.
3. No account exists: a Customer account is created. An account exists: it is linked and its old password is invalidated.
4. User is signed in.

Edge cases: consent denied or window closed returns to login with a message; email belongs to a Staff or Admin account, so sign-in is refused with guidance to use a password; email belongs to a deactivated account, so sign-in is refused.

## 3. Search One-way Trip

1. User picks origin, destination and date, with one-way selected.
2. System lists bookable trips for that route and date.
3. User applies filters and sorting.
4. User opens a trip's details and chooses "Select seats".

Edge cases: no trips found; all trips full; filters remove every result; a trip closes or departs between search and selection, so the details page shows it as unavailable.

## 4. Search Round-trip

1. User selects round-trip and adds a return date.
2. System shows outbound results; user picks one.
3. System shows return results on the reverse route; user picks one.
4. Summary shows both legs and the combined price; user continues to seats.

Edge cases: return date before departure date is blocked; return trips departing before the outbound arrives are not selectable; no return trips, so the user changes the date or continues one-way; changing the outbound clears the return choice.

## 5. Select Seats

1. System loads the seat map with a fresh snapshot and opens the live stream.
2. User selects 1 to 6 seats; the number selected is the passenger count. For round trips, the return leg takes the same number of seats.
3. Seats taken by others change on the map as it happens.
4. User selects Continue.

Edge cases: a selected seat is taken before Continue, so it is deselected with a notice; the stream drops, so the indicator shows and the map resyncs on reconnect; user is not signed in, so they log in and return to the same trip.

## 6. Seat Hold

1. System attempts to hold all selected seats together.
2. Success: seats show as held to everyone else and the 10-minute countdown starts.
3. User proceeds to passenger details.

Edge cases: one or more seats already taken, so nothing is held and the user reselects; two users submit the same seat at once, so exactly one wins; on a round trip the return leg fails, so the outbound hold is released; hold expires, so seats are freed and the user returns to seat selection; user goes back to change seats, so the old hold is released.

## 7. Booking

1. User enters a name and an identity document (national ID or passport number) for each seat, and booking contact details.
2. User reviews legs, seats, passengers and total.
3. User confirms; system creates one booking per trip awaiting payment, each with its own booking reference, together as one order.
4. User is taken to the payment page.

Edge cases: validation errors keep entered data; hold expires during entry, so the booking is refused and the user restarts from seats; double submit creates one booking; the trip is cancelled or closed by Admin mid-flow, so the booking is refused with an explanation.

## 8. Payment Simulation

1. Payment page shows amount, reference and the countdown.
2. User selects "Simulate success" or "Simulate failure".
3. Simulator sends a callback to the system.
4. On success the system confirms every booking of the order, books the seats and issues tickets together (or none, and the payment is refunded in full).
5. User sees the confirmation page.

Edge cases: failure keeps the booking payable and the timer running, and the user may retry; the deadline passes, so payment is disabled and the booking expires; the callback arrives twice, so the second has no effect; success arrives after expiry, so the booking stays expired and the payment is marked for simulated refund; user closes the browser after paying, so the booking still confirms and appears in My Booking.

## 9. Ticket Generation

1. On confirmation the system issues one ticket per passenger per booking, each with a signed QR code.
2. Confirmation page and My Booking show the e-tickets.
3. User downloads the PDF through a short-lived link.

Edge cases: PDF creation or storage fails, so the booking remains confirmed, on-screen tickets still work and the download can be retried; an expired download link is replaced by requesting a new one.

## 10. View My Booking

1. User opens My Booking and sees Upcoming and History.
2. User opens a booking to see its trip, passengers, seats, payment status and check-in status.
3. User opens tickets or downloads the PDF.

Edge cases: a pending booking with a live hold offers "Continue to payment"; expired and cancelled bookings show no tickets; a trip cancelled by Admin shows the booking as cancelled with the reason.

## 11. Cancel Booking

1. User opens a booking and selects Cancel.
2. System shows the rules and what will happen; user confirms.
3. Booking becomes Cancelled, seats are released and broadcast, tickets become invalid.
4. Paid bookings show "Refunded (simulated)".

Edge cases: past the cutoff, departed or a passenger already checked in, so cancel is unavailable with the reason; double submit cancels once; a round trip's two bookings cancel separately once paid (before payment the order cancels whole); staff scanning a cancelled ticket sees "cancelled".

## 12. Staff QR Check-in

1. Staff signs in and opens an assigned trip.
2. Staff opens the scanner and grants camera access.
3. Staff scans the passenger's QR code.
4. System shows the result with passenger, seat, booking status and payment status.
5. On a valid result staff selects "Check in"; manifest and summary update.

Edge cases: already checked in (shows when and by whom); wrong trip (names the correct trip); cancelled or unpaid ticket; forged code; outside the check-in window; trip cancelled; camera denied or unreadable code, so staff switches to manual; staff deactivated mid-shift, so the next action is refused; connection lost, so the check-in is not recorded and staff is told to retry.

## 13. Manual Check-in

1. Staff opens the trip and selects manual check-in.
2. Staff enters the booking reference, or finds the passenger in the manifest.
3. System lists that booking's tickets for this trip with their status.
4. Staff checks in one passenger or all of them.

Edge cases: reference not found; reference belongs to another trip; some passengers already checked in are skipped and reported; same validity rules as a QR scan apply.

## 14. Admin Create Trip

1. Admin opens Trips and selects Create.
2. Admin chooses a route and a bus, then sets departure, arrival and price.
3. System validates and saves the trip as Scheduled with booking open.
4. Admin assigns staff to the trip.
5. Trip appears in customer search.

Edge cases: bus already on an overlapping trip; inactive bus or route cannot be chosen; arrival before departure; departure in the past; later editing a trip with bookings locks bus and price; cancelling a trip with bookings needs confirmation and cancels them.

## 15. Admin Manage Staff

1. Admin opens Staff and selects Create.
2. Admin enters name, email, initial password and a permission preset.
3. Staff member can now log in.
4. Admin assigns the staff member to trips.
5. Admin later edits, changes preset, resets password or deactivates.

Edge cases: duplicate email; deactivation ends access immediately but keeps check-in history; a deactivated staff member cannot be assigned; removing an assignment hides that trip's manifest; Admin cannot deactivate their own account.
