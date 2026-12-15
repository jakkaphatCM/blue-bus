"use client";

import { useTranslations } from "next-intl";
import { useEffect, useRef, type ReactNode, type Ref, type RefObject } from "react";
import { Button } from "@/components/button";
import { DESKTOP_MEDIA, useMediaQuery } from "@/hooks/use-media-query";
import { cn } from "@/lib/utils";
import type { TripFacets, TripFilters } from "../utils/trip-filters";
import { FilterFields } from "./filter-fields";

export interface ModalDialogProps {
  open: boolean;
  onClose: () => void;
  labelledBy: string;
  testId: string;
  className?: string;
  /** Gets focus back on close when the browser leaves it on <body>. */
  triggerRef?: RefObject<HTMLElement | null>;
  children: ReactNode;
}

/**
 * A native modal `<dialog>` kept mounted and opened with `showModal()`, after
 * `features/booking/components/sheet-dialog.tsx`: Esc and a backdrop click
 * close it (the browser returns focus to the opener). It is a bottom sheet;
 * `className` may turn it into a side panel from lg. The content wrapper fills
 * the dialog, so a click on the dialog element itself is a backdrop click.
 */
export function ModalDialog({
  open,
  onClose,
  labelledBy,
  testId,
  className,
  triggerRef,
  children,
}: ModalDialogProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const closeRef = useRef(onClose);
  useEffect(() => {
    closeRef.current = onClose;
  });

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) {
      dialog.showModal();
    } else if (!open && dialog.open) {
      dialog.close();
      if (document.activeElement === null || document.activeElement === document.body) {
        triggerRef?.current?.focus();
      }
    }
  }, [open, triggerRef]);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    const onNativeClose = () => {
      closeRef.current();
    };
    let downOnBackdrop = false;
    const onPointerDown = (event: PointerEvent) => {
      downOnBackdrop = event.target === dialog;
    };
    const onClick = (event: MouseEvent) => {
      const fromBackdrop = downOnBackdrop;
      downOnBackdrop = false;
      if (event.target === dialog && fromBackdrop) dialog.close();
    };
    dialog.addEventListener("close", onNativeClose);
    dialog.addEventListener("pointerdown", onPointerDown);
    dialog.addEventListener("click", onClick);
    return () => {
      dialog.removeEventListener("close", onNativeClose);
      dialog.removeEventListener("pointerdown", onPointerDown);
      dialog.removeEventListener("click", onClick);
      // Unmounting an open modal skips its close steps and drops focus to <body>.
      if (dialog.open) {
        dialog.close();
        if (document.activeElement === null || document.activeElement === document.body) {
          triggerRef?.current?.focus();
        }
      }
    };
  }, [triggerRef]);

  return (
    <dialog
      ref={ref}
      aria-labelledby={labelledBy}
      data-testid={testId}
      className={cn(
        "m-0 mt-auto max-h-[92dvh] w-full max-w-none overflow-y-auto rounded-t-2xl bg-surface p-0 text-ink backdrop:bg-ink/45",
        className,
      )}
    >
      <div className="flex min-h-full flex-col gap-4 px-5 pt-5 pb-[max(1.5rem,env(safe-area-inset-bottom))] lg:p-5">
        <span
          aria-hidden="true"
          className="h-1 w-10 flex-none self-center rounded-full bg-divider lg:hidden"
        />
        {open ? children : null}
      </div>
    </dialog>
  );
}

export interface FilterSheetProps {
  open: boolean;
  onClose: () => void;
  title: string;
  filters: TripFilters;
  facets: TripFacets;
  /** Kept for the caller's contract; the sheet's footer does not depend on it. */
  activeCount: number;
  /** How many trips the filters keep: the "Show N trips" label. */
  shown: number;
  onChange: (next: TripFilters) => void;
  onClear: () => void;
  triggerRef?: RefObject<HTMLElement | null>;
}

/** Below lg a bottom sheet of toggle chips; from lg a right side panel of checkbox rows. */
export function FilterSheet({
  open,
  onClose,
  title,
  filters,
  facets,
  shown,
  onChange,
  onClear,
  triggerRef,
}: FilterSheetProps) {
  const t = useTranslations("trips.filters");
  const wide = useMediaQuery(DESKTOP_MEDIA);
  return (
    <ModalDialog
      open={open}
      onClose={onClose}
      labelledBy="filter-sheet-title"
      testId="filter-sheet"
      triggerRef={triggerRef}
      className="lg:mt-0 lg:ml-auto lg:h-dvh lg:max-h-none lg:w-75 lg:rounded-none"
    >
      <div className="flex items-center justify-between gap-2">
        <h2 id="filter-sheet-title" className="m-0 text-base font-semibold">
          {title}
        </h2>
        <button
          type="button"
          aria-label={t("close")}
          data-testid="filter-close"
          onClick={onClose}
          className="inline-flex size-touch items-center justify-center rounded-full text-lg hover:bg-page focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
        >
          <span aria-hidden="true">✕</span>
        </button>
      </div>
      <FilterFields
        filters={filters}
        facets={facets}
        onChange={onChange}
        variant={wide ? "panel" : "sheet"}
      />
      <div className="mt-auto flex gap-2">
        <Button
          intent="ghost"
          className="flex-1 whitespace-nowrap"
          data-testid="filter-sheet-clear"
          onClick={onClear}
        >
          {t("clear")}
        </Button>
        <Button className="flex-1 whitespace-nowrap" data-testid="filter-show" onClick={onClose}>
          {t("show", { count: shown })}
        </Button>
      </div>
    </ModalDialog>
  );
}

export interface FilterButtonProps {
  activeCount: number;
  onClick: () => void;
  ref?: Ref<HTMLButtonElement>;
  className?: string;
}

export function FilterButton({ activeCount, onClick, ref, className }: FilterButtonProps) {
  const t = useTranslations("trips.filters");
  const active = activeCount > 0;
  return (
    <button
      ref={ref}
      type="button"
      data-testid="filter-open"
      aria-haspopup="dialog"
      onClick={onClick}
      className={cn(
        "inline-flex min-h-touch items-center justify-center gap-1.5 rounded-full border px-4 text-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand",
        active
          ? "border-brand bg-brand-subtle font-semibold text-brand"
          : "border-line-strong bg-surface text-ink",
        className,
      )}
    >
      <span aria-hidden="true">⚙</span>
      {active ? t("openCount", { count: activeCount }) : t("open")}
    </button>
  );
}
