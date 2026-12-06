"use client";

import { useEffect, useLayoutEffect, useRef, type ReactNode, type RefObject } from "react";
import { cn } from "@/lib/utils";

export interface ModalDialogProps {
  /** The call the dialog started is running: Esc and the backdrop do nothing. */
  busy: boolean;
  /** Esc, the backdrop, or the browser closing the dialog. */
  onClose: () => void;
  /** Focused when the dialog opens: the safe choice, so Enter never does the harm. */
  initialFocusRef: RefObject<HTMLElement | null>;
  labelledBy: string;
  describedBy?: string;
  testId: string;
  /**
   * Extra classes on the `<dialog>`, e.g. a wider modal or a full-height sheet;
   * `open:flex open:flex-col` lets a list inside scroll instead of the dialog.
   */
  className?: string;
  children: ReactNode;
}

/**
 * A native modal `<dialog>`: a bottom sheet below lg, a centred modal from lg
 * (after the client app's `sheet-dialog.tsx`). It is open while mounted (the
 * caller mounts it to open and unmounts it to close), so every opening starts
 * from a fresh form and a fresh mutation. Unmounting closes it first (a
 * layout-effect cleanup runs before React removes the node), so the browser
 * returns focus to the control that opened it; if that control is gone (the
 * action changed the page), focus is left alone.
 */
export function ModalDialog({
  busy,
  onClose,
  initialFocusRef,
  labelledBy,
  describedBy,
  testId,
  className,
  children,
}: ModalDialogProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const closeRef = useRef(onClose);
  const busyRef = useRef(busy);
  useEffect(() => {
    closeRef.current = onClose;
    busyRef.current = busy;
  });

  useLayoutEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    const opener = document.activeElement;
    if (!dialog.open) dialog.showModal();
    initialFocusRef.current?.focus();

    const dismiss = () => {
      // The call is on its way: its answer decides what happens.
      if (!busyRef.current) closeRef.current();
    };
    const onCancel = (event: Event) => {
      event.preventDefault();
      dismiss();
    };
    // The browser may close it anyway (a second Esc): keep the state in step.
    const onNativeClose = () => {
      // Our own cleanup's close() lands after a re-open (strict mode): ignore it.
      if (!dialog.open) closeRef.current();
    };
    // Close on the backdrop's click, not its pointerdown, so the tap's click
    // cannot land on the page underneath.
    let downOnBackdrop = false;
    const onPointerDown = (event: PointerEvent) => {
      downOnBackdrop = event.target === dialog;
    };
    const onClick = (event: MouseEvent) => {
      const fromBackdrop = downOnBackdrop;
      downOnBackdrop = false;
      if (event.target === dialog && fromBackdrop) dismiss();
    };
    dialog.addEventListener("cancel", onCancel);
    dialog.addEventListener("close", onNativeClose);
    dialog.addEventListener("pointerdown", onPointerDown);
    dialog.addEventListener("click", onClick);
    return () => {
      dialog.removeEventListener("cancel", onCancel);
      dialog.removeEventListener("close", onNativeClose);
      dialog.removeEventListener("pointerdown", onPointerDown);
      dialog.removeEventListener("click", onClick);
      // Removing an open dialog skips its close steps and drops focus to
      // <body>; closing it restores focus to the opener.
      if (dialog.open) dialog.close();
      if (
        opener instanceof HTMLElement &&
        opener.isConnected &&
        (document.activeElement === null || document.activeElement === document.body)
      ) {
        opener.focus();
      }
    };
  }, [initialFocusRef]);

  return (
    <dialog
      ref={ref}
      aria-labelledby={labelledBy}
      aria-describedby={describedBy}
      data-testid={testId}
      className={cn(
        // Bottom sheet. No padding here: a click on the dialog element itself
        // is a backdrop click, so the content wrapper fills it.
        "m-0 mt-auto max-h-[92dvh] w-full max-w-none overflow-y-auto rounded-t-2xl bg-surface p-0 text-ink backdrop:bg-ink/45",
        // Centred modal.
        "lg:m-auto lg:max-h-[calc(100dvh-4rem)] lg:w-125 lg:max-w-[calc(100vw-4rem)] lg:rounded-2xl lg:shadow-xl",
        className,
      )}
    >
      {/* With `open:flex open:flex-col` on the dialog (a long list), the content
          fills it and may shrink so a list inside can scroll on its own; the
          space below the content in a fixed-height sheet is then not backdrop. */}
      <div className="flex min-h-0 flex-1 flex-col gap-3.5 px-5 pt-5 pb-[max(1.75rem,env(safe-area-inset-bottom))] lg:p-6">
        <span
          aria-hidden="true"
          className="h-1 w-10 flex-none self-center rounded-full bg-divider lg:hidden"
        />
        {children}
      </div>
    </dialog>
  );
}

/** The two buttons at a dialog's foot: stacked below lg, side by side (action right) from lg. */
export const DIALOG_ACTIONS = "flex flex-col gap-2.5 lg:mt-1 lg:flex-row-reverse lg:justify-start";
