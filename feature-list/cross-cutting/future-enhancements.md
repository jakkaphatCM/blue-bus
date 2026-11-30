# Future Enhancements

Outside the 7-day scope. Not part of any priority tier.

| Feature | Why excluded |
| --- | --- |
| Reviews and ratings of buses, operators or drivers | Not part of the booking lifecycle; adds moderation work |
| Loyalty and referral programs | Separate points ledger and rules engine |
| Coupons and promotion campaigns | Changes pricing, payment and refund logic everywhere |
| Dynamic pricing | Needs demand data and pricing rules; conflicts with the price snapshot simplicity |
| Real payment gateway and real refunds | External accounts, compliance and reconciliation; simulation shows the same engineering concepts |
| Per-leg cancellation and partial passenger cancellation | Multiplies booking states and refund cases |
| Seat change and booking modification after payment | Requires re-reservation and price-difference handling |
| Guest booking and saved passenger profiles | Explicitly excluded; adds identity and data-retention questions |
| Chat support and support ticket system | A separate product area |
| Driver management and driver mobile app | Not needed for search, booking or boarding |
| Bus maintenance management | Fleet operations, unrelated to ticketing |
| Recurring trip schedule generation | Trips are created one at a time in the MVP |
| Segment booking between intermediate stops | Turns seat availability into a per-segment problem |
| Free-form seat layout editor | Templates cover the demo's needs |
| Granular permission matrix for staff | Two presets are enough for this scope |
| Advanced analytics and complex revenue reports | The dashboard covers basic counts and sums |
| Multi-operator marketplace, commission and settlement | Contradicts the single-operator scope |
| Native mobile application | Responsive web covers customers and staff |
| Push, SMS and LINE notifications | External integrations with their own approval and cost |
| Email notifications beyond password recovery | Useful, but not required by the confirmed scope |
| Offline check-in for staff | Needs local data sync and conflict resolution |
| Additional languages and currencies | Thai, English and THB only for now |
