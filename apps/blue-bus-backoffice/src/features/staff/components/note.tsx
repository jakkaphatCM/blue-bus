import type { ReactNode } from "react";

/** A neutral grey note (the mockup's `.info`): context, not an alert. */
export function Note({ testId, children }: { testId?: string; children: ReactNode }) {
  return (
    <p
      data-testid={testId}
      className="rounded-field border border-divider bg-[#f1f5f9] px-3.5 py-3 text-sm leading-normal text-[#334155]"
    >
      {children}
    </p>
  );
}
