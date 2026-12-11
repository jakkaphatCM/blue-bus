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
  openCancelOutcome,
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
   * This Admin's cancel went through (seen in the reloaded booking, also when
   * the answer was lost: 5xx, network); `refund` is the refunded amount
   * (decimal string). The page shows X3.
   */
  onDone: (refund: string) => void;
  /**
   * The booking is cancelled, but not by this press (a 409, or it changed
   * before any press). The page closes the dialog without X3.
   */
  onAlreadyCancelled: () => void;
}

/**
 * X1 / X1-m: the Admin cancels a paid booking. Every consequence is listed
 * before the press, the note is required (Admin only, never emailed), and the
 * safe choice is focused first. The mutation reloads the booking after any
 * answer, and the outcome is judged from that booking (`settledCancelOutcome`):
 * cancelled by this press closes the dialog with X3 (also when the answer was
 * lost), cancelled by someone else closes it without X3, no longer allowed
 * shows the X2 reason and stops offering confirm.
 */
export function CancelBookingDialog({
  booking,
  onClose,
  onDone,
  onAlreadyCancelled,
}: CancelBookingDialogProps) {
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
  // An attempt is on its way: nothing is judged until its answer is in.
  const [sending, setSending] = useState(false);
  // The last attempt's answer (null error: success) and the note it was sent
  // with; set together with `sending` going false, so the reloaded booking is
  // never judged without the answer that came with it.
  const [settled, setSettled] = useState<{ error: ApiError | null; note: string } | null>(null);
  const busy = cancel.isPending || sending;

  const outcome: SettledCancelOutcome = busy
    ? null
    : settled
      ? settledCancelOutcome(booking, settled.error)
      : // Before any press the booking may change under the Admin.
        openCancelOutcome(booking);
  const refused = outcome?.kind === "refused";
  // The booking is cancelled: the dialog closes.
  const closing = outcome?.kind === "done" || outcome?.kind === "alreadyCancelled" ? outcome : null;
  const finished = closing !== null;
  const doneRefund = closing?.kind === "done" ? closing.refund : null;

  const onDoneRef = useRef(onDone);
  const onAlreadyRef = useRef(onAlreadyCancelled);
  const closeSent = useRef(false);
  useEffect(() => {
    onDoneRef.current = onDone;
    onAlreadyRef.current = onAlreadyCancelled;
  });
  const closingKind = closing?.kind ?? null;
  useEffect(() => {
    if (closingKind === null || closeSent.current) return;
    closeSent.current = true;
    if (closingKind === "done" && doneRefund !== null) onDoneRef.current(doneRefund);
    else onAlreadyRef.current();
  }, [closingKind, doneRefund]);

  const seats = booking.legs.flatMap((leg) => leg.seats.map((seat) => seat.seatNo)).join(", ");
  const pendingRequest = booking.cancellation.request?.status === "pending";
  const length = cancelNoteLength(note);

  // The server's note error stands until the note is edited.
  const serverNoteError = outcome?.kind === "note" && settled?.note === note ? outcome.code : null;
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
    if (inFlight.current || refused || finished) return;
    const invalid = clientNoteError(note);
    if (invalid) {
      setNoteError(invalid);
      return;
    }
    inFlight.current = true;
    setNoteError(null);
    setSettled(null);
    setSending(true);
    let error: ApiError | null = null;
    try {
      // Success writes the cancelled booking into the cache, and the booking
      // is reloaded after any answer before this resolves: the effect above
      // then sees it and closes.
      await cancel.mutateAsync(note.trim());
    } catch (raw) {
      error = parseApiError(raw);
    } finally {
      inFlight.current = false;
    }
    setSettled({ error, note });
    setSending(false);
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
            disabled={busy || refused || finished}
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
            disabled={busy || refused || finished}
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

/**
 * Focuses the notice once, when it appears: the dialog just closed and its
 * opener ("ยกเลิกการจอง") is gone, so focus would otherwise fall to <body>.
 */
function useFocusOnMount() {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    ref.current?.focus();
  }, []);
  return ref;
}

const NOTICE_FOCUS = "focus-visible:outline-2 focus-visible:outline-brand";

/** X3: shown above the cards once the Admin's cancel went through. */
export function CancelledNotice({ amount }: { amount: string }) {
  const t = useTranslations("bookings.detail");
  const ref = useFocusOnMount();
  return (
    <Alert
      ref={ref}
      tabIndex={-1}
      tone="success"
      data-testid="booking-cancelled-notice"
      className={NOTICE_FOCUS}
    >
      {t("cancelledNotice", { amount: formatCurrency(Number(amount)) })}
    </Alert>
  );
}

/**
 * The press found the booking already cancelled (by another Admin, a trip
 * cancel, a request approval): no X3, the cancellation card names who did it.
 */
export function AlreadyCancelledNotice() {
  const t = useTranslations("bookings.detail");
  const ref = useFocusOnMount();
  return (
    <Alert
      ref={ref}
      tabIndex={-1}
      tone="info"
      data-testid="booking-already-cancelled-notice"
      className={NOTICE_FOCUS}
    >
      {t("alreadyCancelledNotice")}
    </Alert>
  );
}
