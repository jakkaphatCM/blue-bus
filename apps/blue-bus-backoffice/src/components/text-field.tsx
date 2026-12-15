import { type InputHTMLAttributes, type ReactNode, type Ref } from "react";
import { cn } from "@/lib/utils";

export type TextFieldProps = InputHTMLAttributes<HTMLInputElement> & {
  /** Used for the input id and its `data-testid`. */
  id: string;
  label: ReactNode;
  /** Field name for the error's `data-testid="field-error-<field>"`. */
  field: string;
  /** Already translated error text. */
  error?: string;
  hint?: ReactNode;
  /**
   * Keep the label for screen readers only. The input then starts at the top of the field,
   * so a control overlaid on it (an icon, an inline button) can centre on the input.
   */
  hideLabel?: boolean;
  /** Control placed inside the input's end edge, e.g. a show/hide button. */
  suffix?: ReactNode;
  ref?: Ref<HTMLInputElement>;
};

/** Labelled 48px input with hint and error wiring (aria-invalid/-describedby). */
export function TextField({
  id,
  label,
  field,
  error,
  hint,
  hideLabel = false,
  suffix,
  className,
  ...inputProps
}: TextFieldProps) {
  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;
  const describedBy = [error ? errorId : undefined, hint && !error ? hintId : undefined]
    .filter(Boolean)
    .join(" ");
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className={hideLabel ? "sr-only" : "text-sm font-medium"}>
        {label}
      </label>
      <div className="relative flex flex-col">
        <input
          id={id}
          data-testid={id}
          aria-invalid={error ? true : undefined}
          aria-describedby={describedBy || undefined}
          className={cn(
            "h-field rounded-field border border-line-strong bg-surface px-3.5 text-base text-ink focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand",
            error && "border-danger-strong",
            suffix && "pe-20",
            className,
          )}
          {...inputProps}
        />
        {suffix ? <div className="absolute inset-y-0 end-1 flex items-center">{suffix}</div> : null}
      </div>
      {error ? (
        <p id={errorId} data-testid={`field-error-${field}`} className="text-caption text-danger">
          {error}
        </p>
      ) : hint ? (
        <p id={hintId} className="text-caption text-muted">
          {hint}
        </p>
      ) : null}
    </div>
  );
}
