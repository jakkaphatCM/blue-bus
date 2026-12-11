"use client";

import { useTranslations } from "next-intl";
import { useEffect, useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { errorMessageKey, fieldErrorMessageKey } from "@/features/auth";
import { parseApiError, type ApiError } from "@/lib/api-error";
import { formatCurrency } from "@/lib/format-currency";
import { cn } from "@/lib/utils";
import { useCancelBooking } from "../api/use-bookings";
import { NOTE_MAX, type BookingDetail } from "../types";
import {
  cancelNoteLength,
  settledCancelOutcome,
  validateCancelNote,
  type SettledCancelOutcome,
} from "../utils/cancel-note";
import { CANCEL_REASON_KEY } from "../utils/labels";

/** A note error code: the client's own check or the server's `fields[].code` on `note`. */
type NoteError = string;

function clientNoteError(note: string): NoteError | null {
  const invalid = validateCancelNote(note);
  if (invalid === "required") return "REQUIRED";
  if (invalid === "tooLong") return "TOO_LONG";
  return null;
}

export interface CancelBookingDialogProps {
  booking: BookingDetail;
  /** "ไม่ใช่ตอนนี้", Esc or the backdrop (ignored while the call runs). */
  onClose: () => void;
  /**
   * The booking is cancelled (seen in the reloaded booking, even when the
   * answer was an error); `refund` is the refunded amount (decimal string).
   */
  onDone: (refund: string) => void;
}

/**
 * X1 / X1-m: the Admin cancels a paid booking. Every consequence is listed
 * before the press, the note is required (Admin only, never emailed), and the
 * safe choice is focused first. The mutation reloads the booking after any
 * answer, and the outcome is judged from that booking (`settledCancelOutcome`):
 * cancelled closes the dialog with X3 even if the answer was an error; no
 * longer allowed shows the X2 reason and stops offering confirm.
 */
export function CancelBookingDialog({ booking, onClose, onDone }: CancelBookingDialogProps) {
  const t = useTranslations("bookings.detail.cancelDialog");
  const tBookings = useTranslations("bookings");
  const tRoot = useTranslations();
  const titleId = useId();
  const bodyId = useId();
  const noteId = useId();
  const noteHintId = useId();
  const keepRef = useRef<HTMLButtonElement>(null);
  // Set before the first await: a second press in the same tick never sends twice.
  const inFlight = useRef(false);
  const cancel = useCancelBooking(booking.id);
  const [note, setNote] = useState("");
  // The client's own note check (cleared by a valid note).
  const [noteError, setNoteError] = useState<NoteError | null>(null);
  // An attempt was sent: from then on the reloaded booking decides.
  const [submitted, setSubmitted] = useState(false);
  // The last attempt's error and the note it was sent with.
  const [lastError, setLastError] = useState<{ error: ApiError; note: string } | null>(null);
  const busy = cancel.isPending;

  const outcome: SettledCancelOutcome = submitted
    ? settledCancelOutcome(booking, busy ? null : (lastError?.error ?? null))
    : booking.adminCancel.allowed
      ? null
      : // Changed under the Admin before any press (another Admin, a check-in).
        { kind: "refused", reason: booking.adminCancel.reason };
  const refused = outcome?.kind === "refused";
  const doneRefund = outcome?.kind === "done" ? outcome.refund : null;

  const onDoneRef = useRef(onDone);
  const doneSent = useRef(false);
  useEffect(() => {
    onDoneRef.current = onDone;
  });
  useEffect(() => {
    if (doneRefund === null || doneSent.current) return;
    doneSent.current = true;
    onDoneRef.current(doneRefund);
  }, [doneRefund]);

  const seats = booking.legs.flatMap((leg) => leg.seats.map((seat) => seat.seatNo)).join(", ");
  const pendingRequest = booking.cancellation.request?.status === "pending";
  const length = cancelNoteLength(note);

  // The server's note error stands until the note is edited.
  const serverNoteError =
    outcome?.kind === "note" && lastError?.note === note ? outcome.code : null;
  const shownNoteError = noteError ?? serverNoteError;
  const noteMessage =
    shownNoteError === null
      ? null
      : shownNoteError === "REQUIRED"
        ? t("required")
        : tRoot(fieldErrorMessageKey(shownNoteError), { max: NOTE_MAX });

  const failureMessage =
    outcome?.kind === "refused"
      ? outcome.reason
        ? tBookings(CANCEL_REASON_KEY[outcome.reason])
        : tRoot(errorMessageKey("CANCELLATION_NOT_ALLOWED"))
      : outcome?.kind === "message"
        ? tRoot(errorMessageKey(outcome.code))
        : null;

  const submit = async () => {
    if (inFlight.current || refused || doneRefund !== null) return;
    const invalid = clientNoteError(note);
    if (invalid) {
      setNoteError(invalid);
      return;
    }
    inFlight.current = true;
    setNoteError(null);
    setLastError(null);
    setSubmitted(true);
    try {
      // Success writes the cancelled booking into the cache: the effect above
      // sees it and closes with X3.
      await cancel.mutateAsync(note.trim());
    } catch (raw) {
      setLastError({ error: parseApiError(raw), note });
    } finally {
      inFlight.current = false;
    }
  };

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={keepRef}
      labelledBy={titleId}
      describedBy={bodyId}
      testId="cancel-booking-dialog"
      className="lg:w-135"
    >
      <h2 id={titleId} className="text-lg font-bold">
        {t("title", { reference: booking.reference })}
      </h2>
      <ul id={bodyId} className="flex list-disc flex-col gap-1 pl-5 text-sm leading-relaxed">
        <li>
          {t.rich("refund", {
            amount: formatCurrency(Number(booking.total)),
            b: (chunks) => <b>{chunks}</b>,
          })}
        </li>
        <li>{t("seats", { seats })}</li>
        {pendingRequest ? <li>{t("request")}</li> : null}
        <li className="break-all">{t("email", { email: booking.contact.email })}</li>
      </ul>
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void submit();
        }}
        className="flex flex-col gap-3.5"
      >
        <div className="flex flex-col gap-1.5">
          <label htmlFor={noteId} className="text-sm font-semibold">
            {t("note")}
          </label>
          <textarea
            id={noteId}
            rows={3}
            value={note}
            disabled={busy || refused || doneRefund !== null}
            placeholder={t("placeholder")}
            aria-invalid={noteMessage ? true : undefined}
            aria-required="true"
            aria-describedby={noteHintId}
            data-testid="cancel-booking-note"
            onChange={(event) => {
              const next = event.target.value;
              setNote(next);
              // After a failed check, re-check as the Admin types.
              if (noteError !== null) setNoteError(clientNoteError(next));
            }}
            className={cn(
              "min-h-20 rounded-field border border-line-strong bg-surface px-3.5 py-2.5 text-base leading-normal text-ink placeholder:text-line-strong focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand disabled:opacity-60",
              noteMessage && "border-danger-strong",
            )}
          />
          <div id={noteHintId} className="flex items-start justify-between gap-3">
            <span
              role="alert"
              data-testid="cancel-booking-note-error"
              className="text-caption text-danger"
            >
              {noteMessage}
            </span>
            <span
              className={cn(
                "flex-none text-caption text-muted tabular-nums",
                length > NOTE_MAX && "text-danger",
              )}
            >
              {t("counter", { count: length, max: NOTE_MAX })}
            </span>
          </div>
        </div>
        <p className="rounded-field border border-warn-border bg-warn-subtle px-3.5 py-2.5 text-caption text-warn-foreground">
          {t("irreversible")}
        </p>
        {failureMessage ? (
          <Alert tone="error" data-testid="cancel-booking-error">
            {failureMessage}
          </Alert>
        ) : null}
        <div className={DIALOG_ACTIONS}>
          <Button
            type="submit"
            intent="danger-solid"
            size="lg"
            data-testid="cancel-booking-confirm"
            disabled={busy || refused || doneRefund !== null}
            aria-busy={busy}
            className="lg:whitespace-nowrap"
          >
            {t("confirm")}
          </Button>
          <Button
            ref={keepRef}
            intent="outline"
            size="lg"
            data-testid="cancel-booking-keep"
            disabled={busy}
            onClick={onClose}
          >
            {t("keep")}
          </Button>
        </div>
      </form>
    </ModalDialog>
  );
}

/** X3: shown above the cards once the Admin's cancel went through. */
export function CancelledNotice({ amount }: { amount: string }) {
  const t = useTranslations("bookings.detail");
  return (
    <Alert tone="success" data-testid="booking-cancelled-notice">
      {t("cancelledNotice", { amount: formatCurrency(Number(amount)) })}
    </Alert>
  );
}
