"use client";

import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { errorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import { formatCurrency } from "@/lib/format-currency";
import { useApproveCancellation } from "../api/use-cancellation-requests";
import type { CancellationReview } from "../types";
import { decisionOutcome, type DecisionExit } from "../utils/decision";
import { seatsLabel } from "../utils/review";

export interface ApproveDialogProps {
  review: CancellationReview;
  /** "ยกเลิก", Esc or the backdrop. */
  onClose: () => void;
  /** The decision is done, or the page must change (stale, gone). */
  onExit: (exit: DecisionExit) => void;
}

/**
 * A3: confirm the approval. "ยกเลิก" is focused first; the refund is recorded
 * and sent to the payment method. Other failures show in the dialog and leave it open.
 */
export function ApproveDialog({ review, onClose, onExit }: ApproveDialogProps) {
  const t = useTranslations("cancellations.approve");
  const tRoot = useTranslations();
  const titleId = useId();
  const bodyId = useId();
  const cancelRef = useRef<HTMLButtonElement>(null);
  const approve = useApproveCancellation(review.request.id);
  const [errorCode, setErrorCode] = useState<string | null>(null);
  const busy = approve.isPending;
  const { booking } = review;

  const confirm = async () => {
    if (busy) return;
    setErrorCode(null);
    try {
      await approve.mutateAsync();
      onExit({ kind: "done" });
    } catch (raw) {
      const error = parseApiError(raw);
      const outcome = decisionOutcome(error);
      if (outcome.kind === "stale" || outcome.kind === "gone") onExit(outcome);
      else setErrorCode(error.code);
    }
  };

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={cancelRef}
      labelledBy={titleId}
      describedBy={bodyId}
      testId="approve-dialog"
    >
      <h2 id={titleId} className="text-lg font-bold">
        {t("title", { reference: booking.reference })}
      </h2>
      <ul id={bodyId} className="flex list-disc flex-col gap-1 pl-5 text-sm leading-relaxed">
        <li>{t("line1", { count: booking.tickets.length })}</li>
        <li>{t("line2", { seats: seatsLabel(booking.legs, t("and")) })}</li>
        <li>{t("line3", { total: formatCurrency(Number(booking.total)) })}</li>
      </ul>
      <p className="text-caption text-muted">{t("irreversible")}</p>
      {errorCode ? (
        <Alert tone="error" data-testid="approve-error">
          {tRoot(errorMessageKey(errorCode))}
        </Alert>
      ) : null}
      <div className={DIALOG_ACTIONS}>
        <Button
          size="lg"
          data-testid="approve-confirm"
          disabled={busy}
          aria-busy={busy}
          onClick={() => void confirm()}
          className="lg:whitespace-nowrap"
        >
          {t("confirm")}
        </Button>
        <Button
          ref={cancelRef}
          intent="outline"
          size="lg"
          data-testid="approve-cancel"
          disabled={busy}
          onClick={onClose}
        >
          {t("cancel")}
        </Button>
      </div>
    </ModalDialog>
  );
}
