"use client";

import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";

export type CheckInTab = "manifest" | "history";

/** The "รายชื่อ / ประวัติ" tab strip shared by the Staff and Admin passenger pages. */
export function CheckInTabs({
  idPrefix,
  tab,
  onTab,
  manifestCount,
  historyCount,
}: {
  /** Ids are `${idPrefix}-tab-<id>`; the panel is `${idPrefix}-panel`. */
  idPrefix: string;
  tab: CheckInTab;
  onTab: (tab: CheckInTab) => void;
  manifestCount: number;
  historyCount: number;
}) {
  const t = useTranslations("checkIn");
  return (
    <div role="tablist" className="flex gap-1 border-b border-line">
      {(["manifest", "history"] as const).map((id) => (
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
          {t(`tabs.${id}`, { count: id === "manifest" ? manifestCount : historyCount })}
        </button>
      ))}
    </div>
  );
}
