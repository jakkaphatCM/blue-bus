"use client";

import { useEffect, useId, useRef, type ReactNode, type RefObject } from "react";
import { DESKTOP_MEDIA, useMediaQuery } from "@/hooks/use-media-query";
import { cn } from "@/lib/utils";

export interface PopoverSheetProps {
  open: boolean;
  /** Asked to close: Esc, ×, backdrop, outside click or Tab out. */
  onClose: () => void;
  /** The button that opened it; focus returns here on close. */
  triggerRef: RefObject<HTMLElement | null>;
  /** Focused once the panel shows. Defaults to the panel's first control. */
  initialFocusRef?: RefObject<HTMLElement | null>;
  /** Sheet heading below lg (and the dialog's accessible name). */
  title: string;
  closeLabel: string;
  id?: string;
  /** Extra classes, mostly the popover width from lg. */
  className?: string;
  "data-testid"?: string;
  children: ReactNode;
}

/**
 * One native `<dialog>` that is a popover anchored under its trigger from
 * `lg` (`show()`, inside a `relative` parent) and a bottom sheet below it
 * (`showModal()`: the browser gives the inert background and focus trap).
 * Children render only while open, so their state resets on every open.
 */
export function PopoverSheet({
  open,
  onClose,
  triggerRef,
  initialFocusRef,
  title,
  closeLabel,
  id,
  className,
  "data-testid": testId,
  children,
}: PopoverSheetProps) {
  const desktop = useMediaQuery(DESKTOP_MEDIA);
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  const wasOpen = useRef(false);
  // Outside clicks and Tab out move focus on their own; everything else
  // (Esc, ×, a choice) hands it back to the trigger.
  const restoreFocus = useRef(true);
  // Set while this component closes the dialog itself, so the resulting
  // `close` event isn't mistaken for the browser closing it.
  const selfClosing = useRef(false);
  const onCloseRef = useRef(onClose);
  useEffect(() => {
    onCloseRef.current = onClose;
  });

  const shut = (dialog: HTMLDialogElement) => {
    if (!dialog.open) return;
    selfClosing.current = true;
    dialog.close();
  };

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (!open) {
      shut(dialog);
      if (wasOpen.current && restoreFocus.current) triggerRef.current?.focus();
      wasOpen.current = false;
      restoreFocus.current = true;
      return;
    }
    const modal = !desktop;
    // Crossing the breakpoint while open swaps popover and sheet.
    if (dialog.open && dialog.matches(":modal") !== modal) shut(dialog);
    if (!dialog.open) {
      if (modal) dialog.showModal();
      else dialog.show();
    }
    wasOpen.current = true;
    const first = dialog.querySelector<HTMLElement>("input, button:not(:disabled), [tabindex='0']");
    (initialFocusRef?.current ?? first)?.focus();
  }, [open, desktop, triggerRef, initialFocusRef]);

  useEffect(() => {
    const dialog = ref.current;
    if (!open || !dialog) return;
    selfClosing.current = false;
    const dismiss = (restore: boolean) => {
      restoreFocus.current = restore;
      onCloseRef.current();
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      event.preventDefault();
      dismiss(true);
    };
    const onCancel = (event: Event) => {
      event.preventDefault();
      dismiss(true);
    };
    const onNativeClose = () => {
      if (selfClosing.current) {
        selfClosing.current = false;
        return;
      }
      dismiss(true);
    };
    // Sheet: dismiss on the backdrop's click, not its pointerdown. Closing on
    // pointerdown would let the tap's later click land on whatever was under
    // the backdrop (a field, a trip card's link).
    let downOnBackdrop = false;
    const onPointerDown = (event: PointerEvent) => {
      const target = event.target as Node;
      if (dialog.matches(":modal")) {
        // The backdrop belongs to the dialog element itself.
        downOnBackdrop = target === dialog;
        return;
      }
      if (dialog.contains(target) || triggerRef.current?.contains(target)) return;
      dismiss(false);
    };
    const onClick = (event: MouseEvent) => {
      const fromBackdrop = downOnBackdrop;
      downOnBackdrop = false;
      if (dialog.matches(":modal") && event.target === dialog && fromBackdrop) dismiss(true);
    };
    // Popover: focus leaving both the panel and its trigger (Tab, Shift+Tab
    // past the trigger) closes it. Moving between the two keeps it open.
    const onFocusOut = (event: FocusEvent) => {
      if (dialog.matches(":modal")) return;
      const next = event.relatedTarget as Node | null;
      // null: a click on something unfocusable; pointerdown decides that.
      if (!next || dialog.contains(next) || triggerRef.current?.contains(next)) return;
      dismiss(false);
    };
    // Shift+Tab can put focus back on the trigger with the popover open.
    const onTriggerKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      event.preventDefault();
      dismiss(true);
    };
    const trigger = triggerRef.current;
    dialog.addEventListener("keydown", onKeyDown);
    dialog.addEventListener("cancel", onCancel);
    dialog.addEventListener("close", onNativeClose);
    dialog.addEventListener("focusout", onFocusOut);
    dialog.addEventListener("click", onClick);
    trigger?.addEventListener("focusout", onFocusOut);
    trigger?.addEventListener("keydown", onTriggerKeyDown);
    document.addEventListener("pointerdown", onPointerDown);
    return () => {
      dialog.removeEventListener("keydown", onKeyDown);
      dialog.removeEventListener("cancel", onCancel);
      dialog.removeEventListener("close", onNativeClose);
      dialog.removeEventListener("focusout", onFocusOut);
      dialog.removeEventListener("click", onClick);
      trigger?.removeEventListener("focusout", onFocusOut);
      trigger?.removeEventListener("keydown", onTriggerKeyDown);
      document.removeEventListener("pointerdown", onPointerDown);
    };
  }, [open, triggerRef]);

  return (
    <dialog
      ref={ref}
      id={id}
      aria-labelledby={titleId}
      data-testid={testId}
      className={cn(
        // Bottom sheet.
        "m-0 mt-auto max-h-[85dvh] w-full max-w-none overflow-hidden rounded-t-2xl bg-surface p-0 text-ink backdrop:bg-ink/45 open:flex open:flex-col",
        // Popover under the trigger.
        "lg:absolute lg:top-[calc(100%+8px)] lg:right-auto lg:left-0 lg:z-30 lg:max-h-105 lg:rounded-card lg:border lg:border-line lg:shadow-popover",
        className,
      )}
    >
      <div className="flex shrink-0 flex-col px-5 pt-2 lg:hidden">
        <span aria-hidden="true" className="h-1 w-10 self-center rounded-full bg-divider" />
        <div className="flex items-center justify-between pt-2">
          <h2 id={titleId} className="text-lg font-bold">
            {title}
          </h2>
          <button
            type="button"
            aria-label={closeLabel}
            onClick={() => {
              restoreFocus.current = true;
              onClose();
            }}
            className="-mr-2.5 flex min-h-touch min-w-touch items-center justify-center rounded-full text-muted hover:bg-page focus-visible:outline-2 focus-visible:outline-brand"
          >
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2.5"
              strokeLinecap="round"
              aria-hidden="true"
            >
              <path d="M6 6l12 12M18 6L6 18" />
            </svg>
          </button>
        </div>
      </div>
      {open ? children : null}
    </dialog>
  );
}
