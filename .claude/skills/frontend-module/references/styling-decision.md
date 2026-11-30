# Styling — Decision

## When to Use This Reference

- Trigger: adding any styled component, page, or CSS entry point.
- Use before writing a `.css` file, a `className`, or a variant-styled component.

## Decision

1. **Nothing specified** (no styling approach instructed)
   → **Tailwind CSS** for utility styling, **cn** (clsx + tailwind-merge) for conditional class composition, **class-variance-authority (cva)** for component variants.

2. **Entry point** — always `src/style/main.css`, regardless of feature. Import it once at the app root (e.g. `main.tsx`), never per-feature.
   - `src/style/` is top-level, sibling to `features/`, `components/`, `hooks/`.
   - Feature/component files never define their own separate CSS entry point.

3. **Approach specified** (project already names a CSS-in-JS lib, CSS Modules, styled-components, etc.)
   → Follow that instead. Only the default above applies when nothing is instructed.

## Usage Split

- **Tailwind**: base utility classes, layout, spacing, color — applied directly in `className`.
- **cn**: composing/toggling/merging classes (e.g. `active && "..."`, ternaries, overriding a passed-in `className` prop) — don't hand-roll template-string class concatenation, don't call `clsx` directly.
- **cva**: components with named variants (size, intent, state) — define the variant map once with `cva(...)`, don't branch Tailwind strings ad hoc per prop.

`cn` wraps `clsx` with `tailwind-merge` so conflicting Tailwind classes (e.g. two `px-*` values) resolve to the last one instead of both being applied. Define once, e.g. `src/lib/utils.ts`:

```ts
import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}
```

```tsx
const button = cva("rounded px-3 py-2", {
  variants: {
    intent: { primary: "bg-blue-600 text-white", ghost: "bg-transparent" },
    size: { sm: "text-sm", md: "text-base" },
  },
});

<button className={cn(button({ intent, size }), disabled && "opacity-50")} />
```

## Rules & Constraints

- Don't add a second styling system (CSS Modules, styled-components, emotion) alongside Tailwind unless instructed — one styling layer per project.
- Don't hand-roll variant logic with nested ternaries once a component has 2+ variant axes — use `cva`.
- `src/style/main.css` is the only global stylesheet; feature-local visual tweaks stay in Tailwind classes on the component, not in new CSS files.
</content>
