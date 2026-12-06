"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { z } from "zod";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { errorMessageKey, fieldErrorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import { cn } from "@/lib/utils";
import { useRejectCancellation } from "../api/use-cancellation-requests";
import type { CancellationReview } from "../types";
import { decisionOutcome, noteLength, type DecisionExit } from "../utils/decision";
import { REJECT_NOTE_MAX, rejectNoteSchema } from "../utils/queue";

const rejectFormSchema = z.object({ note: rejectNoteSchema });
type RejectFormInput = z.input<typeof rejectFormSchema>;
type RejectFormOutput = z.output<typeof rejectFormSchema>;

export interface RejectDialogProps {
  review: CancellationReview;
  /** "ยกเลิก", Esc or the backdrop. */
  onClose: () => void;
  /** The decision is done, or the page must change (stale, gone). */
  onExit: (exit: DecisionExit) => void;
}

/**
 * A4: reject with a note the customer will see (required, 1-500 characters
 * after trimming). "ยกเลิก" is focused first. The note's error, from the
 * schema or from the server, shows under the textarea.
 */
export function RejectDialog({ review, onClose, onExit }: RejectDialogProps) {
  const t = useTranslations("cancellations.reject");
  const tRoot = useTranslations();
  const titleId = useId();
  const bodyId = useId();
  const noteId = useId();
  const noteHintId = useId();
  const cancelRef = useRef<HTMLButtonElement>(null);
  const reject = useRejectCancellation(review.request.id);
  const [errorCode, setErrorCode] = useState<string | null>(null);
  const busy = reject.isPending;
  const {
    register,
    handleSubmit,
    setError,
    control,
    formState: { errors },
  } = useForm<RejectFormInput, unknown, RejectFormOutput>({
    resolver: zodResolver(rejectFormSchema),
    defaultValues: { note: "" },
  });
  const note = useWatch({ control, name: "note" });
  const noteCode = errors.note?.message;
  const noteError = noteCode
    ? noteCode === "REQUIRED"
      ? t("required")
      : tRoot(fieldErrorMessageKey(noteCode), { max: REJECT_NOTE_MAX })
    : undefined;

  const submit = handleSubmit(async ({ note }) => {
    if (busy) return;
    setErrorCode(null);
    try {
      await reject.mutateAsync(note);
      onExit({ kind: "done" });
    } catch (raw) {
      const error = parseApiError(raw);
      const outcome = decisionOutcome(error);
      if (outcome.kind === "stale" || outcome.kind === "gone") onExit(outcome);
      else if (outcome.kind === "note") setError("note", { type: "server", message: outcome.code });
      else setErrorCode(outcome.code);
    }
  });

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={cancelRef}
      labelledBy={titleId}
      describedBy={bodyId}
      testId="reject-dialog"
    >
      <h2 id={titleId} className="text-lg font-bold">
        {t("title", { reference: review.booking.reference })}
      </h2>
      <p id={bodyId} className="text-lead leading-relaxed">
        {t("body")}
      </p>
      <form noValidate onSubmit={(event) => void submit(event)} className="flex flex-col gap-3.5">
        <div className="flex flex-col gap-1.5">
          <label htmlFor={noteId} className="text-sm font-semibold">
            {t("note")}
          </label>
          <textarea
            id={noteId}
            rows={4}
            disabled={busy}
            placeholder={t("placeholder")}
            aria-invalid={noteError ? true : undefined}
            aria-required="true"
            aria-describedby={noteHintId}
            data-testid="reject-note"
            className={cn(
              "min-h-24 rounded-field border border-line-strong bg-surface px-3.5 py-2.5 text-base leading-normal text-ink placeholder:text-line-strong focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand disabled:opacity-60",
              noteError && "border-danger-strong",
            )}
            {...register("note")}
          />
          <div id={noteHintId} className="flex items-start justify-between gap-3">
            <span data-testid="field-error-note" className="text-caption text-danger">
              {noteError}
            </span>
            <span className="flex-none text-caption text-muted tabular-nums">
              {t("counter", { count: noteLength(note), max: REJECT_NOTE_MAX })}
            </span>
          </div>
        </div>
        {errorCode ? (
          <Alert tone="error" data-testid="reject-error">
            {tRoot(errorMessageKey(errorCode))}
          </Alert>
        ) : null}
        <div className={DIALOG_ACTIONS}>
          <Button
            type="submit"
            intent="danger-solid"
            size="lg"
            data-testid="reject-confirm"
            disabled={busy}
            aria-busy={busy}
            className="lg:whitespace-nowrap"
          >
            {t("confirm")}
          </Button>
          <Button
            ref={cancelRef}
            intent="outline"
            size="lg"
            data-testid="reject-cancel"
            disabled={busy}
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
        </div>
      </form>
    </ModalDialog>
  );
}
