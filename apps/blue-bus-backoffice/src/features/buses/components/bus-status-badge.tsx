"use client";

import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import type { CatalogueStatus } from "../types";

const TONE: Record<CatalogueStatus, string> = {
  active: "border-[#86efac] bg-[#f0fdf4] text-[#166534]",
  inactive: "border-divider bg-surface-sunken text-muted",
};

/** "เปิดใช้งาน" / "ปิดใช้งาน" of a bus. */
export function BusStatusBadge({ status, testId }: { status: CatalogueStatus; testId?: string }) {
  const t = useTranslations("buses.status");
  return (
    <span
      data-testid={testId}
      className={cn(
        "inline-flex flex-none items-center rounded-full border px-2.5 py-0.5 text-caption font-semibold whitespace-nowrap",
        TONE[status],
      )}
    >
      {t(status)}
    </span>
  );
}
