# Router vs Page Analogy — Decision

## When to Use This Reference

- Trigger: scaffolding any frontend/web client, or deciding how navigation should be structured.
- Use before adding `src/pages/`, `src/routes/`, or a router dependency (`react-router`, framework router).

## Decision

1. **App is single-page** (one screen, no navigation between distinct views — no back/forward, no shareable per-view URLs needed)
   → **Page analogy.** No router, no route config. Single root component (e.g. `src/App.tsx`) renders the whole app. Structure internal view-switching (tabs, steps, modals) as local component state, not routes.

2. **App is multi-page AND already on a framework with built-in routing** (Next.js, Remix, SvelteKit, etc.)
   → Use the **framework's native router** (file-based routing / framework router). Do not layer `react-router` (or equivalent) on top — one router per app, not two.

3. **App is multi-page AND has no framework** (plain Vite, CRA, or similar build-tool-only setup)
   → Add a **router as the navigation framework** — `react-router` for React, or the Vite-compatible equivalent for the stack in use. This is the deeploy-lab default for frameworkless multi-page frontends.

## Rules & Constraints

- Don't add a router preemptively to a single-page app — wait until a second page/route is actually needed. Premature routing adds config and indirection with no navigation to justify it.
- Don't add a standalone router on top of a framework that already ships routing — pick one router, not two.
- Migration trigger: re-run this decision the moment either condition flips — the app adopts a framework, or it grows past one page. Don't leave a router in place "just in case" once it's no longer load-bearing, and don't bolt one on retroactively once a second page lands — do it as part of that change, not after.
