# State Management — Decision

## When to Use This Reference

- Trigger: adding any state that outlives a single render — component state, state shared across a few components, or anything reached for a "store" to hold.
- Use before adding `useState`/`useReducer`/`useContext` beyond the trivial case, and before adding any state-management dependency (Redux, Zustand, Jotai, Recoil, Pinia, Vuex, etc).

## Scope: client state only

**Server data (anything fetched from an API) is not "state" in this document's sense** — it lives in the TanStack Query cache per fetching-decision.md. Never mirror fetched data into a Context/store; the cases below cover client-owned state only (UI state, wizards, carts built client-side).

## Decision

1. **State local to one component** (form input, toggle, hover, anything no sibling/parent needs to read)
   → **Framework-native local state.** React: `useState`, or `useReducer` once related fields have interdependent transitions. Vue: `ref`/`reactive` in the component.

2. **State shared across components within one feature** (a feature's own cross-component state — e.g. a multi-step wizard's current step)
   → **Framework-native shared state.** React: `useContext` + a provider. Vue: a composable exposing `ref`/`reactive`, or the project's existing native store pattern. Lives in `features/{name}/store/` per the main structure — this is what that folder is for.

3. **Nothing specified, no external library already in the project**
   → Do **not** reach for Redux/Zustand/Jotai/Recoil (React) or Pinia/Vuex (Vue) by default. Native primitives (1–2 above) are the deeploy-lab default until a real limitation is hit.

4. **External state library explicitly specified, or already used in the project**
   → Use that library as-is. Don't mix it with a parallel native Context/store for the same concern.

## Cross-Feature State

- There is no shared/global store — `features/{a}` cannot reach into `features/{b}`'s state, same as the no-cross-feature-import rule in the main skill.
- If state genuinely needs to cross features, that's a signal to re-examine the feature boundary (maybe it's one feature, not two) or lift the shared piece to page-level composition — not to add a shared store.

## Rules & Constraints

- Don't introduce a state library "for scale" without a concrete need — extra indirection with no problem to justify it.
- Don't use `useContext` for state only one component reads — that's local state, use `useState`.
- Migration trigger: re-run this decision if a feature's local Context starts getting read by 3+ deeply nested consumers with real perf cost (excess re-renders) — that's when `useReducer` + Context splitting, or a native selector-based store, earns its place. Don't pre-optimize for this.
