---
name: frontend-module
description: Enforces deeploy-lab frontend feature-folder structure and import rules whenever planning or adding a module, feature, page, hook, component, or type on the frontend/web client. Use when the user says "add a module", "new feature", "scaffold a feature", "add a page/component/hook", or asks where a new frontend file should go.
license: MIT
metadata:
  author: deeploy-lab
---

# Deeploy Lab Frontend Module

## When to Use This Skill

- Trigger: planning or adding a module/feature/page/component/hook/type on the frontend or web client codebase.
- Trigger keywords: "add module", "new feature", "scaffold feature", "add page", "add component", "add hook", "where does this file go".
- Use before creating any file under `src/features/`, `src/components/`, `src/hooks/`, `src/service/`, or `src/types/`.

## Structure (authoritative)

```
src/
├── pages/                   # route-level page composition — name is user-defined per project:
│                            #   pages/ (default), routers/, or apps/ — pick one, confirm before scaffolding
│                            #   holds the full route view (e.g. LoginPage, SuccessPage); composes
│                            #   feature components — never lives inside features/{name}/
├── features/
│   └── {feature-name}/     # e.g. billing, auth, checkout — illustrative, confirm actual names
│       ├── api/            # feature-owned data layer: transport fn + its TanStack Query hook +
│       │                   #   query-key factory, co-located per action — uses the client from service/
│       ├── components/     # feature-local UI
│       ├── hooks/          # feature-local hooks (non-data; data hooks live in api/)
│       ├── types/          # feature-local types
│       ├── utils/          # feature-local helpers + zod validation schemas (per forms-decision.md)
│       ├── store/          # feature-local state — never shared across features
│       └── index.ts        # public barrel — the ONLY path other layers may import from
├── service/                # shared singleton API client (axios instance + interceptors) and
│                           #   genuinely cross-feature services — feature-specific calls go in
│                           #   that feature's api/, not here
├── components/             # shared UI, flat, sibling to features/
├── hooks/                  # shared hooks, flat, sibling to features/
├── types/                  # shared types, flat, sibling to features/
├── lib/                    # shared utilities (e.g. cn() per styling-decision.md), flat, sibling to features/
└── style/                  # global styling — main.css entry point, default if not instructed
```

Route-level page content lives in the top-level pages folder, even when only one feature uses it (page-per-feature is not grounds for feature-local placement — this is the one exception to the "reused by 2+ features → top-level" rule in step 4, because routing is inherently app-level, not feature-level).

**Framework mapping (Next.js or any framework with built-in routing):** the same structure applies with these translations — `pages/` → `app/` (thin route files composing features, same logic-stays-in-feature rule), `style/main.css` → `app/globals.css`, entry `main.tsx` → `app/layout.tsx`; framework config files (`middleware`/`proxy`, auth, i18n) live where the framework requires. Everything else (`features/`, `components/`, `hooks/`, `lib/`, `service/`, `types/`) is identical. **Never create a `pages/` folder in a Next.js project** — that name activates Next's legacy Pages Router.

## Step-by-Step Instructions

0. **Setting up a brand-new project? GATE — ask the stack first, never assume.** Ask the user: **Vite SPA or Next.js?** (guideline: needs SEO/server rendering/public content → Next.js; internal tool, dashboard, back-office SPA → Vite). Second question: **does this project have roles/permissions?** — if yes, check `references/authz-decision.md` before any role check lands. Then scaffold from the matching template — `task templates:frontend-vite -- <dir>` or `task templates:frontend-next -- <dir>` — instead of hand-building. Only build by hand when neither template fits, and say why. (Auth transport per stack is already decided — see the Auth Transport section in `references/fetching-decision.md`.)
0. **Init or adding repo tooling (hooks/lint/format)?** Check `references/tooling-decision.md` first — **pnpm is the mandatory package manager** (enforced via `only-allow`), and the default tooling set is husky + commitlint + lint-staged + prettier plus the ESLint floor (type-aware strict, jsx-a11y strict, no default exports, import seam) before the first commit lands.
0. **Init or any TS config touched?** Confirm import alias configured — `@/*` → `src/*` (or project equiv) in `tsconfig.json` `paths` + bundler/framework config (Vite `resolve.alias`, webpack, etc). Never leave deep relative imports (`../../../features/...`) as the only option once alias exists. Do this before scaffolding first feature file.
0. **Adding a page or route?** Check `references/routing-decision.md` first — decides router vs single-page analogy before any `pages/`/`routes/` file lands. Once routing is confirmed needed, the page view file goes in the top-level page folder (`pages/` by default; use `routers/` or `apps/` only if the project has already standardized on that name — ask if unconfirmed), never in `features/{name}/pages/`.
0. **Adding a network call?** Check `references/fetching-decision.md` first — decides axios vs data-layer-only vs custom SDK before any `fetch`/service file lands.
0. **Setting up the API client's base URL?** Check for a persisted server env value first (e.g. `VITE_API_HOSTNAME`/`import.meta.env`) — use it if present. If not set, fall back to discovery: every deeploy-lab backend serves its swagger spec at `{API_HOSTNAME}/api/docs/swagger.json` — probe that path to confirm/discover the correct host before hardcoding a default.
0. **Adding any styled component/page?** Check `references/styling-decision.md` first — default is Tailwind CSS + clsx + class-variance-authority, entry point `src/style/main.css`, unless a styling approach is already instructed.
0. **Adding state beyond a single component?** Check `references/state-decision.md` first — default is framework-native (`useState`/`useContext` in React), no external state library, unless already specified.
0. **Adding any component or page?** After placement, check `references/component-conventions.md` — naming/exports (kebab-case files, PascalCase named exports), the five required UI states (Default/Loading/Empty/Error/Success), and the accessibility floor (WCAG AA 4.5:1 contrast, 44px touch targets).
0. **Adding a form?** Check `references/forms-decision.md` first — validation is always a zod schema with the form type derived via `z.infer`, regardless of form size.
1. **Classify the task**: new module/feature, or an addition to an existing feature, or shared/cross-feature code.
2. **New feature**: create `src/features/{feature-name}/` with its own `components/`, `hooks/`, `types/` subfolders. Add `store/` only if the feature needs local state.
3. **Addition to existing feature**: place files inside that feature's own subfolders only — never reach into a sibling feature's internals.
4. **Logic reused by 2+ features**: place it in top-level `src/components` (UI), `src/hooks` (hooks), `src/lib` (plain non-hook utilities, e.g. a currency formatter or `cn()`), `src/types`, or `src/service` — not duplicated inside a feature folder. Types consumed by the shared `src/service` layer also live in `src/types`, never inside a feature (the shared layer must not depend on a feature's internals).
5. **Before finalizing any plan or diff**: check no new import crosses from one `features/{a}` into another `features/{b}`.

## Rules & Constraints

- Each `features/{feature-name}/` is isolated: no direct imports between sibling features (e.g. `features/billing` must not import `features/checkout/components`).
- Layers outside a feature (pages/app, other shared code) import it **only through its `index.ts` barrel** (`@/features/billing`), never a deep path (`@/features/billing/components/...`) — enforced by lint per `tooling-decision.md`. Files inside the feature use relative paths among themselves.
- Cross-feature reuse goes through the shared flat folders (`src/components`, `src/hooks`, `src/lib`, `src/types`) or `src/service` — never through another feature's internals.
- Cross-feature **interaction** is wired at the page level: the page imports from both features and passes callbacks/props down (e.g. `<ProductCard onAddToCart={addToCart}/>` where `addToCart` comes from the cart feature's public barrel, both imported by the page). Features never call each other directly — the page is the only place two features meet.
- There is no shared `store/` — state stays feature-owned by design. Do not add one.
- Folder names in the diagram above (`billing`, `auth`, `checkout`) are illustrative — confirm the target repo's actual feature names before assuming; the layer/isolation convention is the hard rule, not the example names.
- Top-level page folder name is user-defined per project, default `pages/`. If a repo hasn't picked one yet, use `pages/` and flag the choice; don't silently rename an existing folder.
- Page files import from `features/{name}/components`, `features/{name}/hooks`, etc. to compose the view — they don't contain feature business logic themselves, that stays in the feature.
- Import alias mandatory on init/TS setup: `@/*` mapped to `src/*` in `tsconfig.json` paths + matching bundler config. All new file plans use `@/features/...`, `@/components/...` etc, not deep relative paths.

## Output Format

A file-placement plan: one target path per new/changed file, each tagged feature-local or shared and justified by the rule that placed it there.

## Example

**Input:**
```
Add a "refund" flow to the billing feature — needs a new hook and a shared currency formatter also used by checkout.
```

**Output:**
```
src/features/billing/hooks/useRefund.ts       — feature-local (only billing needs it)
src/features/billing/components/RefundForm.tsx — feature-local
src/hooks/useCurrencyFormatter.ts              — shared (reused by billing + checkout, goes in top-level hooks/, not duplicated)
```
