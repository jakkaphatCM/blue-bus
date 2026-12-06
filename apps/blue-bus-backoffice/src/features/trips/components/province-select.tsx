"use client";

import { useTranslations } from "next-intl";
import { useEffect, useId, useRef, useState } from "react";
import { cn } from "@/lib/utils";
import type { ProvinceGroup } from "../utils/provinces";
import { ChevronIcon, SearchIcon } from "./icons";
import { ProvinceList, WarningBadge, type ProvinceListProps } from "./province-panel";

/**
 * T7: below xl the province panel is a full-width select at the top
 * ("จังหวัดต้นทาง: กรุงเทพมหานคร ▾", with the count and ⚠). It opens the same
 * searchable list with the same two sections; picking closes it.
 */
export function ProvinceSelect({
  current,
  ...list
}: Omit<ProvinceListProps, "onPick" | "autoFocusSearch"> & { current: ProvinceGroup | undefined }) {
  const t = useTranslations("trips.schedules.province");
  const panelId = useId();
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);

  // Esc or a tap outside closes it.
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    const onDown = (e: PointerEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("keydown", onKey);
    document.addEventListener("pointerdown", onDown);
    return () => {
      document.removeEventListener("keydown", onKey);
      document.removeEventListener("pointerdown", onDown);
    };
  }, [open]);

  return (
    <div ref={rootRef} className="relative" data-testid="province-select">
      <button
        type="button"
        aria-expanded={open}
        aria-controls={panelId}
        onClick={() => {
          setOpen((o) => !o);
        }}
        className={cn(
          "flex min-h-touch w-full items-center gap-2 rounded-field border border-line-strong bg-surface px-3 text-left text-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
          open && "border-brand",
        )}
      >
        <SearchIcon className="size-4 text-faint" />
        <span className="min-w-0">
          {t("current")} <b className="font-semibold">{current?.province ?? "–"}</b>
        </span>
        <ChevronIcon className={cn("size-4 text-muted", open && "rotate-180")} />
        <span className="flex-1" />
        {current ? (
          <>
            <span className="text-caption whitespace-nowrap text-muted">
              {current.slotCount === 0 ? "–" : t("slots", { count: current.slotCount })}
            </span>
            {current.warningCount > 0 ? <WarningBadge count={current.warningCount} /> : null}
          </>
        ) : null}
      </button>
      {open ? (
        <div
          id={panelId}
          className="absolute inset-x-0 top-full z-20 mt-1 overflow-hidden rounded-field border border-line-strong bg-surface shadow-xl"
        >
          <ProvinceList
            {...list}
            autoFocusSearch
            onPick={() => {
              setOpen(false);
            }}
          />
        </div>
      ) : null}
    </div>
  );
}
