# Forms — Decision

## When to Use This Reference

- Trigger: adding any form — new form component, or new fields on an existing one.
- Use before writing form field state or a submit handler.

## Decision

1. **Validation — always, regardless of form size**
   → **zod** schema is the source of truth for validation. Define the schema, then derive the form's type from it with `z.infer` — never hand-write a parallel `type FooForm = { ... }` next to the schema.

   ```ts
   import { z } from "zod";

   export const newPostSchema = z.object({
     patternName: z.string().trim().min(1, "Pattern name is required"),
     caption: z.string().trim().max(280).optional(),
     craftType: z.enum(["knitting", "crochet"]),
   });

   export type NewPostForm = z.infer<typeof newPostSchema>;
   ```

   Always `export` both the schema and the inferred type — the component, submit handler, and any service call use the inferred type, not a hand-written duplicate.

   **Placement:** the schema lives in the owning feature's `utils/` (e.g. `features/checkout/utils/new-post-schema.ts`); a schema genuinely shared by 2+ features moves to the top-level shared layer like any other cross-feature code.

2. **Any form component** (a `<form>` with submit + validation display)
   → **react-hook-form + `@hookform/resolvers/zod`** is the deeploy-lab default — `useForm({ resolver: zodResolver(schema) })`, errors surfaced from `formState.errors` — because it's what the team's real projects run on. Never hand-roll per-field error/touched/dirty tracking with `useState` alongside it.

3. **Single throwaway input that is not a form** (an inline filter box, a search field with no submit/validation UI)
   → Native `useState` is enough; if it grows a submit handler + validation display, it has become case 2.

4. **Form library already specified/in use** (Formik, etc.)
   → Follow that instead, still with zod as the validation schema if the library supports a resolver/adapter for it.

## Rules & Constraints

- Don't scatter ad hoc `if (!field.trim())`-style checks in the submit handler once a schema exists — all validation logic lives in the zod schema, not split between the schema and handler.
- Don't hand-write a form's type separately from its schema — `z.infer` is the only source, so schema and type can't drift.
- Don't mix the two modes in one component — a form either goes through react-hook-form or it's a non-form input (case 3), never `useState` fields + a partial `useForm`.

## Canonical Example — RHF + zod + mutation

The full chain (schema → form → mutation → server error back into the form). A
live RHF example is in `templates/frontend-*/src/features/cart/components/discount-form.tsx`;
`useCreateRefund` is the mutation hook from `fetching-decision.md`'s example:

```tsx
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { refundSchema, type RefundInput } from "../utils/refund-schema";
import { useCreateRefund } from "../api/use-refunds";

export function RefundForm() {
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<RefundInput>({ resolver: zodResolver(refundSchema) });
  const createRefund = useCreateRefund();

  const onValid = (input: RefundInput) => {
    createRefund.mutate(input, {
      onError: () => {
        setError("root", { message: "ส่งคำขอคืนเงินไม่สำเร็จ ลองใหม่อีกครั้ง" });
      },
    });
  };

  return (
    <form onSubmit={handleSubmit(onValid)} noValidate>
      <label htmlFor="amount">จำนวนเงิน</label>
      <input
        id="amount"
        {...register("amountThb")}
        aria-invalid={errors.amountThb !== undefined}
        aria-describedby={errors.amountThb ? "amount-error" : undefined}
      />
      {errors.amountThb ? (
        <p id="amount-error" role="alert">{errors.amountThb.message}</p>
      ) : null}
      {errors.root ? <p role="alert">{errors.root.message}</p> : null}
      <button type="submit" disabled={createRefund.isPending}>
        {createRefund.isPending ? "กำลังส่ง..." : "ส่งคำขอ"}
      </button>
    </form>
  );
}
```

Anchors that make this the standard shape:

- `onSubmit={handleSubmit(onValid)}` — the idiomatic RHF form; the ESLint floor
  sets `no-misused-promises` with `checksVoidReturn: { attributes: false }`
  (tooling-decision.md) precisely so this works without a void-wrap.
- **Field errors** come from the zod schema via `formState.errors.<field>`;
  **server/submit errors** go through `setError("root", ...)` — never a separate
  `useState<string>` next to RHF.
- Submit button disables on `mutation.isPending` — pending state comes from the
  mutation, not local state.
- Every error element keeps the a11y pairing: `aria-invalid` + `aria-describedby`
  + `role="alert"` (component-conventions.md).
