"use client";

import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import type { BusType } from "../types";

const TONE: Record<BusType, string> = {
  standard: "border-divider bg-surface-sunken text-muted",
  vip: "border-[#fcd34d] bg-pending-subtle text-pending-foreground",
};

/** "มาตรฐาน" (grey) / "VIP" (amber). */
export function BusTypeBadge({ type, testId }: { type: BusType; testId?: string }) {
  const t = useTranslations("buses.type");
  return (
    <span
      data-testid={testId}
      className={cn(
        "inline-flex flex-none items-center rounded-full border px-2.5 py-0.5 text-caption font-semibold whitespace-nowrap",
        TONE[type],
      )}
    >
      {t(type)}
    </span>
  );
}
