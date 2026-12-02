import { type HTMLAttributes, type ReactNode } from "react";
import { cn } from "@/lib/utils";

export type StatusCardProps = HTMLAttributes<HTMLDivElement> & {
  icon: ReactNode;
  iconTone: "brand" | "danger";
  title: ReactNode;
};

/** Centered result card (reset link sent, link no longer valid). */
export function StatusCard({
  icon,
  iconTone,
  title,
  className,
  children,
  ...props
}: StatusCardProps) {
  return (
    <div
      className={cn(
        "flex flex-col items-center gap-4 rounded-card border border-line bg-surface px-5 py-6 text-center",
        className,
      )}
      {...props}
    >
      <div
        className={cn(
          "flex size-14 items-center justify-center rounded-full",
          iconTone === "brand" ? "bg-brand-subtle text-brand" : "bg-danger-subtle text-danger",
        )}
      >
        {icon}
      </div>
      <h1 className="text-heading font-bold">{title}</h1>
      {children}
    </div>
  );
}
