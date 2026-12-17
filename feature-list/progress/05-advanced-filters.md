# 05 — Advanced filters

Spec: [features/05-advanced-filters.md](../features/05-advanced-filters.md)
Last updated: 2026-12-17

## Status

| App | State | Notes |
| --- | --- | --- |
| API | n/a | Filters run in the client over the day's results; no API change. |
| Client | merged | PR #51 (`feat/trips-advanced-filters`). One-way and round-trip (outbound and return lists): desktop filter side bar on every list, mobile bottom sheets. |
| Backoffice | n/a | |

## Decisions

- 2026-12-15: filter and sort state lives only in the `/trips` URL, written with `history.replaceState` — Next 16 syncs it into `useSearchParams` with no server round trip and no history entry; `router.replace` re-renders the server page on every click, and `nuqs` is a new dependency for the same mechanism.
- 2026-12-15: facet counts (next to each window and bus type) count the whole day's results, not the set narrowed by the other filters — the numbers stay stable while the customer clicks.
- 2026-12-15: a `bus` URL value naming a type absent from the results is dropped, and price is clamped into the bounds; a range equal to the full bounds counts as no filter — stale or hand-edited links cannot produce a silent empty list.
- 2026-12-15: changing the outbound keeps both the outbound and the return filter params (`withOut`); a new search (`toSearchUrl`) clears them.
- 2026-12-15: layout A (desktop side bar, mobile bottom sheet). On the round-trip return step at desktop a "ตัวกรอง (n)" button opens a right panel, because the return step already has the 21.25rem summary aside and a third column would leave the list too narrow.
- 2026-12-15 (user decision after seeing the built pages, supersedes the line above): the return step gets the same side bar and list width as the outbound step. To free the right column, the round-trip summary (`RoundTripBar`) is now a bar fixed to the bottom at every width (it already was on mobile), not a sticky aside from lg. This changes the feature 06 desktop layout of the return step.
- 2026-12-15: sheets and the side panel are native `<dialog>` modals (`ModalDialog` in `filter-sheet.tsx`), like `sheet-dialog.tsx`.
- 2026-12-15: every seat-page link back to the results uses the remembered results URL (`useResultsHref`, `sessionStorage`) when it matches, so filters survive the seat map.
- 2026-12-15: list params are written with the commas unencoded (`time=morning,evening`, `queryString` in `search-params.ts`) to match the design.

## Open items / next steps

- [ ] `ModalDialog`'s `onClose` fires twice on a programmatic close (native `close` event after our own).
- [ ] The sort sheet picks and closes on radio `onChange`, so arrow keys pick and close in one step.
- [ ] `FilterSheet` hard-codes the title id `filter-sheet-title`; `FilterSheet` still takes an `activeCount` prop it does not use.
- [ ] Weak `toContain` assertions in some component tests; `FilterSidebar` and `FilterButton` have no tests of their own.
- [ ] The bottom bar has no `env(safe-area-inset-bottom)` padding. Note (2026-12-17): no page sets `viewport-fit=cover`, so every `env(safe-area-inset-*)` is 0 today; that has to come first.
- [ ] The sticky side bar can sit under the bottom bar on short desktop screens.
- [x] Accepted (2026-12-17), until a third dialog needs it: `ModalDialog` lives in `filter-sheet.tsx`; move it to `src/components/` if a third dialog needs it.
- [x] Accepted (2026-12-17), test ids only (DOM ids come from `useId`): below lg the hidden side bar stays mounted, so its field test ids are duplicated while the sheet is open (E2E scopes to `filter-sidebar`).

## Gotchas

- Filter checkboxes are controlled by the URL, so they flip a tick after the click: in Playwright use `click()` then `toBeChecked()`, not `check()`.
- The E2E spec runs at the default desktop viewport; the sort `<select>` and the side bar only exist from lg.

## Key files

- `apps/blue-bus-client/src/features/trips/utils/trip-filters.ts` (read, write, apply, facets)
- `apps/blue-bus-client/src/features/trips/hooks/use-trip-filters.ts`
- `apps/blue-bus-client/src/features/trips/components/filter-fields.tsx`, `filter-sidebar.tsx`, `filter-sheet.tsx`, `sort-control.tsx`
- `apps/blue-bus-client/e2e/filters.spec.ts`
