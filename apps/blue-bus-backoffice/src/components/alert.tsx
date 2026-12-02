import { cva, type VariantProps } from "class-variance-authority";
import { type HTMLAttributes } from "react";
import { cn } from "@/lib/utils";

const alertVariants = cva(
  "flex items-start gap-2.5 rounded-field border px-3.5 py-3 text-sm leading-normal",
  {
    variants: {
      tone: {
        error: "border-danger-border bg-danger-subtle text-danger-foreground",
        warn: "border-warn-border bg-warn-subtle text-warn-foreground",
        success: "border-success-border bg-success-subtle text-success-foreground",
        info: "border-transparent bg-brand-subtle text-brand-subtle-foreground",
      },
    },
    defaultVariants: { tone: "error" },
  },
);

export type AlertTone = NonNullable<VariantProps<typeof alertVariants>["tone"]>;

export type AlertProps = HTMLAttributes<HTMLDivElement> & VariantProps<typeof alertVariants>;

function AlertIcon({ tone }: { tone: AlertTone }) {
  return (
    <svg
      width="20"
      height="20"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="mt-px flex-none"
    >
      <circle cx="12" cy="12" r="9" />
      {tone === "success" ? (
        <path d="M8 12.5l2.5 2.5L16 9.5" />
      ) : tone === "info" ? (
        <path d="M12 11v5M12 8h.01" />
      ) : (
        <path d="M12 8v5M12 16h.01" />
      )}
    </svg>
  );
}

/**
 * Inline message with an icon. Errors and warnings announce themselves
 * (`role="alert"`); success and info are polite (`role="status"`).
 */
export function Alert({ tone, className, children, ...props }: AlertProps) {
  const resolved: AlertTone = tone ?? "error";
  return (
    <div
      role={resolved === "error" || resolved === "warn" ? "alert" : "status"}
      className={cn(alertVariants({ tone: resolved }), className)}
      {...props}
    >
      <AlertIcon tone={resolved} />
      <div>{children}</div>
    </div>
  );
}
