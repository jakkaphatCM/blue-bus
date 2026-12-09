"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useEffect, useId, useRef, type ReactNode } from "react";
import { buttonVariants } from "@/components/button";
import { orderPayHref } from "@/lib/order-urls";
import { cn } from "@/lib/utils";
import type { ReplaceBookingAsk } from "../utils/replace-ask";

export interface ReplaceBookingSheetProps {
  /** The pick waiting for consent; null keeps the dialog closed. */
  ask: ReplaceBookingAsk | null;
  /** The pending order's seats per booking (departure order), when the client knows them. */
  bookingSeats: string[][] | null;
  /** The replacing hold call is running. */
  busy: boolean;
  onConfirm: () => void;
  /** Esc or the backdrop: keep the order and stay on the map. */
  onClose: () => void;
}

/**
 * M5/D5 (B2, B6): holding new seats cancels the pending order with every
 * booking of it, so ask first, naming each booking's reference. A native
 * modal `<dialog>`: a bottom sheet below lg, a centred modal from lg. The
 * danger button resends the hold with `replaceOrderId`; the secondary one
 * goes back to the order's pay page and is focused first, so Enter never
 * cancels an order by accident.
 */
export function ReplaceBookingSheet({
  ask,
  bookingSeats,
  busy,
  onConfirm,
  onClose,
}: ReplaceBookingSheetProps) {
  const t = useTranslations("booking");
  const tPay = useTranslations("payment.seatSheet");
  const ref = useRef<HTMLDialogElement>(null);
  const keepRef = useRef<HTMLAnchorElement>(null);
  const titleId = useId();
  const bodyId = useId();
  const open = ask !== null;
  const closeRef = useRef(onClose);
  const busyRef = useRef(busy);
  useEffect(() => {
    closeRef.current = onClose;
    busyRef.current = busy;
  });

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (!open) {
      if (dialog.open) dialog.close();
      return;
    }
    if (!dialog.open) dialog.showModal();
    keepRef.current?.focus();
  }, [open]);

  useEffect(() => {
    const dialog = ref.current;
    if (!open || !dialog) return;
    const dismiss = () => {
      // The replacing call is on its way: its answer decides what happens.
      if (!busyRef.current) closeRef.current();
    };
    const onCancel = (event: Event) => {
      event.preventDefault();
      dismiss();
    };
    // The browser may close it anyway (a second Esc): keep the state in step.
    const onNativeClose = () => {
      closeRef.current();
    };
    // Close on the backdrop's click, not its pointerdown, so the tap's click
    // cannot land on the seat map underneath.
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
    };
  }, [open]);

  const b = (chunks: ReactNode) => <strong className="font-semibold">{chunks}</strong>;
  // Round trip: "ขาไป 2C, 2D · ขากลับ 2A, 2B"; one way: "2C, 2D" as before.
  const seatsText = (legs: string[][]) => {
    const [outbound, ret] = legs;
    return outbound && ret
      ? t("pendingNewSeatsRound", { outbound: outbound.join(", "), ret: ret.join(", ") })
      : legs.flat().join(", ");
  };
  const newSeats = seatsText(ask?.picks.map((p) => p.seatNos) ?? []);
  const bookingSeatCount = bookingSeats?.flat().length ?? 0;
  // Every booking of the order: "AAAAAA" or "AAAAAA, BBBBBB".
  const refs = { references: ask?.references.join(", ") ?? "" };

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      aria-describedby={bodyId}
      data-testid="replace-booking-sheet"
      className={cn(
        // Bottom sheet. No padding here: a click on the dialog element itself
        // is a backdrop click, so the content wrapper below fills it.
        "m-0 mt-auto w-full max-w-none rounded-t-2xl bg-surface p-0 text-ink backdrop:bg-ink/45",
        // Centred modal.
        "lg:m-auto lg:w-140 lg:max-w-[calc(100vw-4rem)] lg:rounded-2xl lg:shadow-popover",
      )}
    >
      {ask ? (
        <div className="flex flex-col gap-3.5 px-5 pt-5 pb-[max(1.75rem,env(safe-area-inset-bottom))] lg:p-6">
          <span
            aria-hidden="true"
            className="h-1 w-10 flex-none self-center rounded-full bg-divider lg:hidden"
          />
          <h2 id={titleId} className="text-lg font-semibold">
            {ask.waitingPayment ? tPay("title") : t("pendingTitle")}
          </h2>
          <p id={bodyId} className="text-sm leading-relaxed">
            {ask.waitingPayment
              ? tPay("body", refs)
              : bookingSeats && bookingSeatCount > 0
                ? t.rich("pendingBody", {
                    ...refs,
                    seats: seatsText(bookingSeats),
                    newSeats,
                    b,
                  })
                : t.rich("pendingBodyNoSeats", {
                    ...refs,
                    newSeats,
                    b,
                  })}
          </p>
          {ask.waitingPayment ? (
            <div className="flex flex-col gap-2.5 lg:mt-1 lg:flex-row-reverse lg:justify-start">
              <Link
                ref={keepRef}
                href={orderPayHref(ask.orderId)}
                data-testid="replace-booking-cancel"
                className={cn(
                  buttonVariants({ size: "lg" }),
                  "font-semibold lg:px-4.5 lg:whitespace-nowrap",
                )}
              >
                {tPay("toBooking", refs)}
              </Link>
              <button
                type="button"
                data-testid="replace-booking-close"
                onClick={onClose}
                className={cn(
                  buttonVariants({ intent: "ghost", size: "lg" }),
                  // Plain text in M6: the sheet opens under the pointer that pressed the
                  // bottom bar, so no hover tint on mobile (same as the outline button).
                  "font-semibold text-ink hover:bg-transparent hover:text-ink lg:px-4.5 lg:whitespace-nowrap lg:hover:bg-brand-subtle",
                )}
              >
                {tPay("close")}
              </button>
            </div>
          ) : (
            <div className="flex flex-col gap-2.5 lg:mt-1 lg:flex-row-reverse lg:justify-start">
              <button
                type="button"
                data-testid="replace-booking-confirm"
                disabled={busy}
                aria-busy={busy}
                onClick={onConfirm}
                className={cn(
                  buttonVariants({ size: "lg" }),
                  "bg-danger font-semibold text-brand-foreground hover:bg-danger-foreground hover:text-brand-foreground lg:px-4.5 lg:whitespace-nowrap",
                )}
              >
                {t("cancelAndHold")}
              </button>
              <Link
                ref={keepRef}
                href={orderPayHref(ask.orderId)}
                data-testid="replace-booking-cancel"
                className={cn(
                  buttonVariants({ intent: "outline", size: "lg" }),
                  // The mobile sheet opens under the pointer that pressed the
                  // bottom bar's button: no hover tint there, it stays white (M5).
                  "font-semibold hover:bg-surface lg:px-4.5 lg:whitespace-nowrap lg:hover:bg-page",
                )}
              >
                {t("gotoPending")}
              </Link>
            </div>
          )}
        </div>
      ) : null}
    </dialog>
  );
}
