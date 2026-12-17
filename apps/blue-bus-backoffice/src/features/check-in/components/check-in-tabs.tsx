"use client";

import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";

export type CheckInTab = "manifest" | "history" | "seats";

/**
 * The "รายชื่อ / ประวัติ" tab strip shared by the Staff and Admin passenger
 * pages; `withSeats` adds "ผังที่นั่ง" (MAN-02, Staff only).
 */
export function CheckInTabs({
  idPrefix,
  tab,
  onTab,
  manifestCount,
  historyCount,
  withSeats = false,
}: {
  /** Ids are `${idPrefix}-tab-<id>`; the panel is `${idPrefix}-panel`. */
  idPrefix: string;
  tab: CheckInTab;
  onTab: (tab: CheckInTab) => void;
  manifestCount: number;
  historyCount: number;
  withSeats?: boolean;
}) {
  const t = useTranslations("checkIn");
  return (
    <div role="tablist" className="flex gap-1 border-b border-line">
      {(withSeats
        ? (["manifest", "history", "seats"] as const)
        : (["manifest", "history"] as const)
      ).map((id) => (
        <button
          key={id}
          type="button"
          role="tab"
          id={`${idPrefix}-tab-${id}`}
          aria-selected={tab === id}
          aria-controls={`${idPrefix}-panel`}
          data-testid={`${idPrefix}-tab-${id}`}
          onClick={() => {
            onTab(id);
          }}
          className={cn(
            "-mb-px min-h-touch border-b-2 px-3.5 text-sm font-semibold md:min-h-0 md:py-2",
            tab === id ? "border-brand text-brand" : "border-transparent text-muted hover:text-ink",
          )}
        >
          {id === "seats"
            ? t("tabs.seats")
            : t(`tabs.${id}`, { count: id === "manifest" ? manifestCount : historyCount })}
        </button>
      ))}
    </div>
  );
}
