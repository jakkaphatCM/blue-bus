import { type ReactNode, type Ref, type SelectHTMLAttributes } from "react";
import { cn } from "@/lib/utils";

export type SelectProps = SelectHTMLAttributes<HTMLSelectElement> & {
  /** Classes of the wrapper (width, margins); `className` goes to the `<select>`. */
  wrapperClassName?: string;
  children: ReactNode;
  ref?: Ref<HTMLSelectElement>;
};

/**
 * A native `<select>` with its own chevron: the browser arrow is hidden
 * (`appearance-none`) and an inline one sits 12px from the right edge, so the
 * arrow never touches the border. Same height, radius, border and focus ring
 * as `TextField`; 44px minimum on mobile.
 */
export function Select({ className, wrapperClassName, children, ...selectProps }: SelectProps) {
  return (
    <div className={cn("relative", wrapperClassName)}>
      <select
        className={cn(
          "h-field w-full appearance-none rounded-field border border-line-strong bg-surface pr-10 pl-3.5 text-base text-ink focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand disabled:cursor-not-allowed disabled:bg-page disabled:text-muted disabled:opacity-60 aria-invalid:border-danger-strong max-md:min-h-touch",
          className,
        )}
        {...selectProps}
      >
        {children}
      </select>
      <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 right-3 size-4 -translate-y-1/2 text-muted"
      >
        <path d="m6 9 6 6 6-6" />
      </svg>
    </div>
  );
}
