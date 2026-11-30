# Roles / Permissions (Authorization) — Decision

## When to Use This Reference

- Trigger: the setup gate's second question ("does this project have roles/permissions?")
  answered yes, or role checks / permission gating appear mid-project.
- Use before writing any `if (user.role === ...)` check.

## Decision

1. **No roles/permissions** (single user type) → nothing to add. Don't scaffold
   authz "just in case".

2. **Roles/permissions exist** → **CASL** (`@casl/ability` + `@casl/react`),
   structured as four files in `src/lib/casl/` (pattern proven in production):
   - `types.ts` — `Role`, `Actions`, `Subjects` unions + `AppAbility` type
   - `rules.ts` — `defineRulesFor(user)`: the ONLY place rules live, per role,
     with ownership conditions (e.g. `can("manage", "Product", { sellerId: user.id })`)
     + `defineEmptyRules()` for the signed-out state
   - `ability.ts` — `createAbilityFor(user)` / `createEmptyAbility()` factories
   - `index.ts` — public barrel
   - **Next.js only**: add `server.ts` (`getServerAbility()` reading the Auth.js
     session) and never import it from client components — keeps `auth()` out of
     the client bundle. Client side gets ability via a provider + `useAbility()` hook.

## Rules & Constraints

- **No ad-hoc role checks** — every permission question goes through the ability
  (`ability.can("update", subject)`), never `if (role === "admin")` sprinkled in
  components. One rules file = one place the permission model can be read and reviewed.
- Role comes from the session/auth layer (see fetching-decision.md's auth section),
  never from client-writable state.
- The empty ability (not `undefined`) is the signed-out default — code never
  branches on "is there an ability".
