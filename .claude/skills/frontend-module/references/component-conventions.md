# Component Conventions — Naming, States, Accessibility

## When to Use This Reference

- Trigger: adding or reviewing any component or page — after placement is decided by the main skill.
- Use before writing the component's file, props, or JSX.

## Naming & Exports

- Files: **kebab-case** (`order-card.tsx`); components: **PascalCase named export**. No default exports (enforced via tooling-decision.md's ESLint rule).
- Props type named `<Component>Props`, defined next to the component; types shared beyond the feature move per the main skill's shared-layer rule.
- Type-only imports use `import type`.

## Required UI States (every screen/page-level component)

Every screen must handle all five states — a screen missing one is incomplete, not "MVP":

1. **Default** — data present, normal render
2. **Loading** — skeleton preferred over spinner
3. **Empty** — real empty-state copy, not a blank area
4. **Error** — user-readable message + retry path where applicable
5. **Success** — confirmation feedback for mutations (toast/inline)

Component-level (non-screen) components handle the subset that applies to them (e.g. a list handles Empty; a form handles Error + Success).

A state that genuinely cannot occur on a screen (e.g. Success on a read-only list with no mutation) is declared **N/A with a reason** — a code comment or the MR description — never silently skipped. "Declared N/A" and "forgotten" must be distinguishable to a reviewer.

## Accessibility floor (WCAG AA)

- Text contrast ≥ **4.5:1** against its background — applies to all text, including placeholder and disabled-adjacent copy.
- Interactive touch targets ≥ **44px** (WCAG 2.5.5) — enforce via a spacing token, not per-component magic numbers.
- Every form control has an associated label (the jsx-a11y strict config from tooling-decision.md catches this — fix the markup, don't disable the rule).
- Interactive elements are keyboard-reachable and focus-visible; icon-only buttons get an accessible name (`aria-label`).
- Mobile-first: layout works at 375px width; desktop is progressive enhancement.

## Styling ties

- Colors/spacing come from design tokens (per styling-decision.md) — no hardcoded hex in components.
- Variants via cva, conditional classes via cn — per styling-decision.md's usage split.
