# 04 — Trip details

Spec: [features/04-trip-details.md](../features/04-trip-details.md)
Last updated: 2026-12-15

## Status

| App | State | Notes |
| --- | --- | --- |
| API | bus images done | The seat map carries `busImages` (feature 26, PR #48). The rest of the feature predates this file. |
| Client | bus images done (PR pending) | TDET-01 bus images on the seat page (branch `feat/bus-images-ui`). The rest of the feature predates this file. |
| Backoffice | n/a | |

## Decisions

- 2026-12-15: the client has no separate trip details page; the seat page is its trip details view, so TDET-01's bus images live there (desktop aside: one large photo and two thumbnails; mobile trip card: a strip), each opening a full-screen viewer.
- 2026-12-15 (user): the photos show only while the bus's show-images switch is on (default off, set by an Admin on the bus page); while off the seat map sends `[]` and the page looks as it does for a bus without photos.
- 2026-12-15: a photo that fails to load is dropped, and with none left the gallery renders nothing; the viewer then stays closed until the customer opens it again.

## Open items / next steps

- [ ] Open and merge the `feat/bus-images-ui` PR.

## Gotchas

- `NEXT_PUBLIC_BUS_IMAGE_ORIGIN` must name the store's public origin for `next/image`; a production build refuses to start without it.
