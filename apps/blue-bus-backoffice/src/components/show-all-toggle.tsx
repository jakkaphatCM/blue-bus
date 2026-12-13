"use client";

import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";

export interface ShowAllToggleProps {
  expanded: boolean;
  /** Every row of the list, shown in the collapsed label. */
  total: number;
  /** The id of the list it expands. */
  controls: string;
  onToggle: () => void;
  className?: string;
}

/**
 * The expander under a list collapsed with `visibleRows`: "แสดงทั้งหมด (n)"
 * shows every row in place, "แสดงน้อยลง" collapses it again.
 */
export function ShowAllToggle({
  expanded,
  total,
  controls,
  onToggle,
  className,
}: ShowAllToggleProps) {
  const t = useTranslations("common");
  return (
    <button
      type="button"
      aria-expanded={expanded}
      aria-controls={controls}
      onClick={onToggle}
      className={cn(
        "inline-flex min-h-touch items-center self-start text-sm font-semibold text-brand hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
        className,
      )}
    >
      {expanded ? t("showLess") : t("showAll", { count: total })}
    </button>
  );
}
