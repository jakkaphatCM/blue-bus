"use client";

import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { buttonVariants } from "@/components/button";
import { LegChip } from "@/components/leg-chip";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { parseApiError } from "@/lib/api-error";
import { formatTripDate } from "@/lib/bangkok-time";
import { bookingsByDeparture } from "@/lib/order-bookings";
import { cn } from "@/lib/utils";
import type { Order } from "@/types/order";
import { useCancelOrder } from "../api/use-orders";
import { cancellationErrorAction, type CancellationErrorAction } from "../utils/cancellation";
import { orderSeatNos } from "../utils/order-display";
import { DANGER_SOLID, DIALOG_ACTIONS, SAFE_OUTLINE, SheetDialog } from "./sheet-dialog";

interface OrderCancelDialogProps {
  order: Order;
  onClose: () => void;
  /** Reload the order: the dialog learnt it is out of date. */
  onRefetch: () => void;
}

/**
 * O3: cancel an unpaid order with every booking of it. A round trip names
 * both bookings (they were bought together, so they go together); a one-way
 * order reads as cancelling its booking. "Keep" is focused first. A refusal
 * (a payment started meanwhile, the order was paid) shows the server's reason
 * and reloads the order on close.
 */
function OrderCancelDialog({ order, onClose, onRefetch }: OrderCancelDialogProps) {
  const t = useTranslations("order");
  const tUnpaid = useTranslations("cancellation.unpaid");
  const tLeg = useTranslations("ticket.leg");
  const tRoot = useTranslations();
  const locale = useTimeLocale();
  const titleId = useId();
  const bodyId = useId();
  const keepRef = useRef<HTMLButtonElement>(null);
  const mutation = useCancelOrder(order.id);
  const [failure, setFailure] = useState<CancellationErrorAction | null>(null);
  const busy = mutation.isPending;
  const stale = failure?.refetch === true;
  const bookings = bookingsByDeparture(order);
  const round = bookings.length > 1;
  const seatNos = orderSeatNos(order);

  const close = () => {
    onClose();
    if (stale) onRefetch();
  };

  const confirm = () => {
    if (busy || stale) return;
    setFailure(null);
    mutation.mutate(undefined, {
      onSuccess: onClose,
      onError: (raw) => {
        setFailure(cancellationErrorAction(parseApiError(raw)));
      },
    });
  };

  return (
    <SheetDialog
      busy={busy}
      onClose={close}
      initialFocusRef={keepRef}
      labelledBy={titleId}
      describedBy={bodyId}
      testId="order-cancel-dialog"
    >
      <h2 id={titleId} className="text-lg font-semibold">
        {round
          ? t("cancelTitle", { count: bookings.length })
          : tUnpaid("confirmTitle", { reference: bookings[0]?.reference ?? "" })}
      </h2>
      {round ? (
        <ul className="flex flex-col gap-2 rounded-field border border-line bg-subtle px-3.5 py-3">
          {bookings.map((b, i) => (
            <li key={b.id} className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
              <LegChip tone={i === 0 ? "outbound" : "return"}>
                {tLeg(i === 0 ? "outbound" : "return")}
              </LegChip>
              <span className="font-bold tracking-[0.1em] tabular-nums">{b.reference}</span>
              <span className="text-caption text-muted tabular-nums">
                {t("cancelBookingLine", {
                  date: formatTripDate(b.trip.departureAt, locale),
                  seats: b.seats.map((s) => s.seatNo).join(", "),
                })}
              </span>
            </li>
          ))}
        </ul>
      ) : null}
      <p id={bodyId} className="text-sm leading-relaxed">
        {round
          ? t("cancelBody", { count: bookings.length, seats: seatNos.length })
          : tUnpaid("confirmBody", { seats: seatNos.join(", ") })}
      </p>
      {failure?.messageKey ? (
        <Alert tone="error" data-testid="cancellation-error">
          {tRoot(failure.messageKey)}
        </Alert>
      ) : null}
      <div className={DIALOG_ACTIONS}>
        <button
          type="button"
          data-testid="order-cancel-confirm"
          disabled={busy || stale}
          aria-busy={busy}
          onClick={confirm}
          className={cn(buttonVariants({ size: "lg" }), DANGER_SOLID)}
        >
          {round ? t("cancelAll", { count: bookings.length }) : tUnpaid("confirm")}
        </button>
        <button
          ref={keepRef}
          type="button"
          data-testid="order-cancel-keep"
          disabled={busy}
          onClick={close}
          className={cn(buttonVariants({ intent: "outline", size: "lg" }), SAFE_OUTLINE)}
        >
          {tUnpaid("keep")}
        </button>
      </div>
    </SheetDialog>
  );
}

export interface OrderCancelProps {
  order: Order;
  /** The payment's result is not known yet: cancelling waits for it (P4). */
  awaiting: boolean;
  onRefetch: () => void;
}

/**
 * O1/O3: under the pay button, the red "cancel" link for the whole unpaid
 * order, or why it waits for the payment result.
 */
export function OrderCancel({ order, awaiting, onRefetch }: OrderCancelProps) {
  const t = useTranslations("order");
  const tUnpaid = useTranslations("cancellation.unpaid");
  const [open, setOpen] = useState(false);
  const count = order.bookings.length;
  if (awaiting && !open) {
    return (
      <p data-testid="order-cancel-awaiting" className="text-center text-caption text-muted">
        {tUnpaid("awaiting")}
      </p>
    );
  }
  return (
    <>
      {awaiting ? null : (
        <button
          type="button"
          data-testid="order-cancel"
          onClick={() => {
            setOpen(true);
          }}
          className="-my-1 flex min-h-touch items-center justify-center rounded-field text-lead font-semibold text-danger hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
        >
          {count > 1 ? t("cancelLink", { count }) : tUnpaid("link")}
        </button>
      )}
      {open ? (
        <OrderCancelDialog
          order={order}
          onClose={() => {
            setOpen(false);
          }}
          onRefetch={onRefetch}
        />
      ) : null}
    </>
  );
}
