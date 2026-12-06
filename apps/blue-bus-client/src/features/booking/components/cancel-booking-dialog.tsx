"use client";

import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { buttonVariants } from "@/components/button";
import { parseApiError } from "@/lib/api-error";
import { cn } from "@/lib/utils";
import type { Booking } from "@/types/booking";
import { useCancelBooking } from "../api/use-bookings";
import { bookingSeatNos } from "../utils/booking-display";
import { cancellationErrorAction, type CancellationErrorAction } from "../utils/cancellation";
import { DANGER_SOLID, DIALOG_ACTIONS, SAFE_OUTLINE, SheetDialog } from "./sheet-dialog";

export interface CancelBookingDialogProps {
  booking: Booking;
  onClose: () => void;
  /** Reload the booking: the dialog learnt it is out of date. */
  onRefetch: () => void;
}

/**
 * C7: cancel an unpaid booking at once. "Keep booking" is focused first. A
 * refusal (a payment started meanwhile, the booking was paid) shows the
 * server's reason here and reloads the booking on close.
 */
export function CancelBookingDialog({ booking, onClose, onRefetch }: CancelBookingDialogProps) {
  const t = useTranslations("cancellation.unpaid");
  const tRoot = useTranslations();
  const titleId = useId();
  const bodyId = useId();
  const keepRef = useRef<HTMLButtonElement>(null);
  const mutation = useCancelBooking(booking.id);
  const [failure, setFailure] = useState<CancellationErrorAction | null>(null);
  const busy = mutation.isPending;
  const stale = failure?.refetch === true;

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
      testId="cancel-booking-dialog"
    >
      <h2 id={titleId} className="text-lg font-semibold">
        {t("confirmTitle", { reference: booking.reference })}
      </h2>
      <p id={bodyId} className="text-sm leading-relaxed">
        {t("confirmBody", { seats: bookingSeatNos(booking).join(", ") })}
      </p>
      {failure?.messageKey ? (
        <Alert tone="error" data-testid="cancellation-error">
          {tRoot(failure.messageKey)}
        </Alert>
      ) : null}
      <div className={DIALOG_ACTIONS}>
        <button
          type="button"
          data-testid="cancel-booking-confirm"
          disabled={busy || stale}
          aria-busy={busy}
          onClick={confirm}
          className={cn(buttonVariants({ size: "lg" }), DANGER_SOLID)}
        >
          {t("confirm")}
        </button>
        <button
          ref={keepRef}
          type="button"
          data-testid="cancel-booking-keep"
          disabled={busy}
          onClick={close}
          className={cn(buttonVariants({ intent: "outline", size: "lg" }), SAFE_OUTLINE)}
        >
          {t("keep")}
        </button>
      </div>
    </SheetDialog>
  );
}
