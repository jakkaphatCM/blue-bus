"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { Alert } from "@/components/alert";
import { buttonVariants } from "@/components/button";
import { parseApiError } from "@/lib/api-error";
import { cn } from "@/lib/utils";
import type { Booking, CancellationRequestReason } from "@/types/booking";
import { useRequestCancellation } from "../api/use-bookings";
import {
  CANCELLATION_REASONS,
  cancellationErrorAction,
  cancellationRequestSchema,
  NOTE_MAX,
  noteLength,
  type CancellationErrorAction,
  type CancellationRequestValues,
} from "../utils/cancellation";
import { money } from "./price-lines";
import { DANGER_SOLID, DIALOG_ACTIONS, SAFE_OUTLINE, SheetDialog } from "./sheet-dialog";

interface ParsedValues {
  reason: CancellationRequestReason;
  note: string;
}

const OPTION = cn(
  "flex min-h-touch cursor-pointer items-center gap-2.5 rounded-field border border-divider bg-surface px-3 text-lead",
  "has-checked:border-brand has-checked:bg-brand-subtle/40",
  "has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-brand",
  "has-disabled:cursor-not-allowed has-disabled:opacity-60",
);

export interface CancellationRequestDialogProps {
  booking: Booking;
  onClose: () => void;
  /** Reload the booking: the dialog learnt it is out of date. */
  onRefetch: () => void;
}

/**
 * C2 sheet / CD2 modal: the reason, an optional note (required for "other"),
 * what approval means, then "send request". "Don't send" is focused first.
 * A refusal shows the server's reason here and reloads the booking on close;
 * a request that already exists (another tab) just closes and reloads.
 */
export function CancellationRequestDialog({
  booking,
  onClose,
  onRefetch,
}: CancellationRequestDialogProps) {
  const t = useTranslations("cancellation");
  const tRoot = useTranslations();
  const titleId = useId();
  const noteId = useId();
  const noteHintId = useId();
  const reasonErrorId = useId();
  const keepRef = useRef<HTMLButtonElement>(null);
  const mutation = useRequestCancellation(booking.id);
  const [failure, setFailure] = useState<CancellationErrorAction | null>(null);
  const form = useForm<CancellationRequestValues, unknown, ParsedValues>({
    resolver: zodResolver(cancellationRequestSchema),
    defaultValues: { note: "" },
  });
  const { register, control, handleSubmit, formState } = form;
  const reason = useWatch({ control, name: "reason" });
  const note = useWatch({ control, name: "note" });
  const busy = mutation.isPending;
  // Out of date: only closing (and the reload it brings) is left.
  const stale = failure?.refetch === true;

  const close = () => {
    onClose();
    if (stale) onRefetch();
  };

  const onSubmit = (values: ParsedValues) => {
    if (busy || stale) return;
    setFailure(null);
    mutation.mutate(
      { reason: values.reason, ...(values.note === "" ? {} : { note: values.note }) },
      {
        onSuccess: onClose,
        onError: (raw) => {
          const action = cancellationErrorAction(parseApiError(raw));
          if (action.messageKey === null) {
            onClose();
            onRefetch();
            return;
          }
          setFailure(action);
        },
      },
    );
  };

  const reasonError = formState.errors.reason?.message;
  const noteError = formState.errors.note?.message;
  const other = reason === "other";
  const validTickets = booking.tickets.filter((ticket) => ticket.status === "valid").length;

  return (
    <SheetDialog
      busy={busy}
      onClose={close}
      initialFocusRef={keepRef}
      labelledBy={titleId}
      testId="cancellation-request-dialog"
    >
      <form
        noValidate
        onSubmit={(e) => void handleSubmit(onSubmit)(e)}
        className="flex flex-col gap-3"
      >
        <h2 id={titleId} className="text-lg font-semibold">
          {t("form.title", { reference: booking.reference })}
        </h2>
        <fieldset
          disabled={busy || stale}
          aria-describedby={reasonError ? reasonErrorId : undefined}
          className="flex flex-col gap-2"
        >
          <legend className="mb-2 text-sm font-semibold">{t("form.reasonLabel")}</legend>
          {CANCELLATION_REASONS.map((value) => (
            <label key={value} className={OPTION}>
              <input
                type="radio"
                value={value}
                data-testid={`cancellation-reason-${value}`}
                className="size-4.5 flex-none accent-brand"
                {...register("reason")}
              />
              {t(`reasons.${value}`)}
            </label>
          ))}
          {reasonError ? (
            <span id={reasonErrorId} className="text-caption text-danger">
              {tRoot(reasonError)}
            </span>
          ) : null}
        </fieldset>
        <label htmlFor={noteId} className="text-sm font-semibold">
          {other ? (
            t("form.noteRequiredLabel")
          ) : (
            <>
              {t("form.noteLabel")}{" "}
              <span className="font-normal text-muted">{t("form.noteOptional")}</span>
            </>
          )}
        </label>
        <textarea
          id={noteId}
          rows={3}
          disabled={busy || stale}
          placeholder={t("form.notePlaceholder")}
          aria-invalid={noteError ? true : undefined}
          aria-required={other}
          aria-describedby={noteHintId}
          data-testid="cancellation-note"
          className={cn(
            "min-h-21 rounded-field border border-line-strong bg-surface px-3 py-2.5 text-lead leading-normal placeholder:text-line-strong focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand disabled:opacity-60",
            noteError && "border-danger-strong",
          )}
          {...register("note")}
        />
        <div id={noteHintId} className="-mt-1.5 flex items-start justify-between gap-3">
          <span className="text-caption text-danger">
            {noteError ? tRoot(noteError, { max: NOTE_MAX }) : null}
          </span>
          <span className="flex-none text-xs text-faint tabular-nums">
            {t("form.noteCounter", { count: noteLength(note), max: NOTE_MAX })}
          </span>
        </div>
        <p className="text-caption leading-normal text-muted">
          {t("form.consequence", { tickets: validTickets, total: money(booking.total) })}
        </p>
        {failure?.messageKey ? (
          <Alert tone="error" data-testid="cancellation-error">
            {tRoot(failure.messageKey)}
          </Alert>
        ) : null}
        <div className={DIALOG_ACTIONS}>
          <button
            type="submit"
            data-testid="cancellation-request-submit"
            disabled={busy || stale}
            aria-busy={busy}
            className={cn(buttonVariants({ size: "lg" }), DANGER_SOLID)}
          >
            {t("form.submit")}
          </button>
          <button
            ref={keepRef}
            type="button"
            data-testid="cancellation-request-cancel"
            disabled={busy}
            onClick={close}
            className={cn(buttonVariants({ intent: "outline", size: "lg" }), SAFE_OUTLINE)}
          >
            {t("form.cancel")}
          </button>
        </div>
      </form>
    </SheetDialog>
  );
}
