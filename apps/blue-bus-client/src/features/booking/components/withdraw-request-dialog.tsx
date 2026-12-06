"use client";

import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { buttonVariants } from "@/components/button";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { parseApiError } from "@/lib/api-error";
import { cn } from "@/lib/utils";
import type { Booking } from "@/types/booking";
import { useWithdrawCancellationRequest } from "../api/use-bookings";
import {
  cancellationErrorAction,
  formatDeadline,
  type CancellationErrorAction,
} from "../utils/cancellation";
import { DANGER_SOLID, DIALOG_ACTIONS, SAFE_OUTLINE, SheetDialog } from "./sheet-dialog";

export interface WithdrawRequestDialogProps {
  booking: Booking;
  onClose: () => void;
  /** Reload the booking: the dialog learnt it is out of date. */
  onRefetch: () => void;
}

/**
 * C11 (design C12): withdrawing after the request deadline cannot be undone,
 * so it asks first. "Keep request" is focused first. A refusal (the request
 * was decided meanwhile) shows the server's reason and reloads on close.
 */
export function WithdrawRequestDialog({ booking, onClose, onRefetch }: WithdrawRequestDialogProps) {
  const t = useTranslations("cancellation.withdraw");
  const tRoot = useTranslations();
  const locale = useTimeLocale();
  const titleId = useId();
  const bodyId = useId();
  const keepRef = useRef<HTMLButtonElement>(null);
  const mutation = useWithdrawCancellationRequest(booking.id);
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
      testId="withdraw-request-dialog"
    >
      <h2 id={titleId} className="text-lg font-semibold">
        {t("title")}
      </h2>
      <p id={bodyId} className="text-sm leading-relaxed">
        {t("body", { deadline: formatDeadline(booking.cancellation.requestDeadline, locale) })}
      </p>
      {failure?.messageKey ? (
        <Alert tone="error" data-testid="cancellation-error">
          {tRoot(failure.messageKey)}
        </Alert>
      ) : null}
      <div className={DIALOG_ACTIONS}>
        <button
          type="button"
          data-testid="withdraw-request-confirm"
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
          data-testid="withdraw-request-keep"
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
