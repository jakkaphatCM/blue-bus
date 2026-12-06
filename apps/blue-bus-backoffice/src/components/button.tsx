import { cva, type VariantProps } from "class-variance-authority";
import { type ButtonHTMLAttributes, type Ref } from "react";
import { cn } from "@/lib/utils";

// No "use client": this file has no hooks, so server components can call
// `buttonVariants` to style a <Link> as a button.
export const buttonVariants = cva(
  "inline-flex min-h-touch min-w-touch items-center justify-center gap-2.5 rounded-field font-medium no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:cursor-not-allowed disabled:opacity-60 hover:no-underline",
  {
    variants: {
      intent: {
        primary:
          "bg-brand font-semibold text-brand-foreground hover:bg-brand-hover hover:text-brand-foreground",
        outline: "border border-line-strong bg-surface text-ink hover:bg-page hover:text-ink",
        ghost: "bg-transparent text-brand hover:bg-brand-subtle",
        danger: "bg-transparent text-danger hover:bg-danger-subtle",
        "danger-solid":
          "bg-danger font-semibold text-brand-foreground hover:bg-danger-foreground hover:text-brand-foreground",
        "danger-outline":
          "border border-danger-border bg-surface font-semibold text-danger hover:bg-danger-subtle hover:text-danger",
      },
      size: {
        sm: "px-3 py-2 text-sm",
        md: "px-4 py-2 text-base",
        lg: "h-field px-4 text-base",
      },
      block: {
        true: "w-full",
        false: "",
      },
    },
    defaultVariants: { intent: "primary", size: "md", block: false },
  },
);

export type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> &
  VariantProps<typeof buttonVariants> & { ref?: Ref<HTMLButtonElement> };

export function Button({ className, intent, size, block, type = "button", ...props }: ButtonProps) {
  return (
    <button
      type={type}
      className={cn(buttonVariants({ intent, size, block }), className)}
      {...props}
    />
  );
}
