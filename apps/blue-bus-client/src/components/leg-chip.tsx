import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

/** Which leg of a round trip: the outbound (blue) or the return (amber). */
export type LegTone = "outbound" | "return";

/**
 * The "ขาไป" / "ขากลับ" pill of a round trip's leg: one look on the results
 * (outbound row, return heading) and the seat page (trip card, aside).
 */
export function LegChip({
  tone,
  children,
  className,
}: {
  tone: LegTone;
  children: ReactNode;
  className?: string;
}) {
  return (
    <span
      data-leg={tone}
      className={cn(
        "rounded-full px-2.5 py-0.5 text-caption font-semibold whitespace-nowrap",
        tone === "return"
          ? "bg-return-subtle text-return-foreground"
          : "bg-brand-subtle text-brand-subtle-foreground",
        className,
      )}
    >
      {children}
    </span>
  );
}
