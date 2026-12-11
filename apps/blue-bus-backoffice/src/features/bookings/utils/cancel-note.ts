import type { ApiError } from "@/lib/api-error";
import {
  ADMIN_CANCEL_REASONS,
  NOTE_MAX,
  type AdminCancelReason,
  type BookingDetail,
} from "../types";

/** The note's length as the API counts it: code points (Go runes) after trimming. */
export function cancelNoteLength(note: string): number {
  // eslint-disable-next-line @typescript-eslint/no-misused-spread -- code points on purpose: the API counts Go runes
  return [...note.trim()].length;
}

/** The admin-cancel note: required, 1..500 code points after trimming (like the API). */
export function validateCancelNote(note: string): "required" | "tooLong" | null {
  const length = cancelNoteLength(note);
  if (length === 0) return "required";
  if (length > NOTE_MAX) return "tooLong";
  return null;
}

export type CancelErrorOutcome =
  /** 409: the booking cannot be cancelled (any more); `reason` picks the X2 text. */
  | { kind: "refused"; reason: AdminCancelReason | null }
  /** The server refused the note: shown under the field. */
  | { kind: "note"; code: string }
  /** Anything else: a message in the open dialog. */
  | { kind: "message"; code: string };

function adminCancelReason(value: unknown): AdminCancelReason | null {
  return ADMIN_CANCEL_REASONS.find((reason) => reason === value) ?? null;
}

/** What a failed admin cancel shows in the dialog. */
export function cancelErrorOutcome(error: ApiError): CancelErrorOutcome {
  if (error.status === 409) {
    const field = error.fields.find((f) => f.field === "booking") ?? error.fields[0];
    return { kind: "refused", reason: adminCancelReason(field?.params?.reason) };
  }
  const note = error.fields.find((f) => f.field === "note");
  if (error.code === "VALIDATION_FAILED" && note) return { kind: "note", code: note.code };
  return { kind: "message", code: error.code };
}

export type SettledCancelOutcome =
  /** This Admin's cancel went through: close and show X3 with the refunded amount. */
  | { kind: "done"; refund: string }
  /**
   * The booking is cancelled, but not by this Admin's press (the POST was
   * refused): close without X3 and say it was already cancelled; the
   * cancellation card names who did it.
   */
  | { kind: "alreadyCancelled" }
  | CancelErrorOutcome
  /** Nothing to show: the booking is still cancellable and no error came back. */
  | null;

/** The answer may have been lost after the cancel committed (5xx, network). */
function answerLost(error: ApiError): boolean {
  return error.status === 0 || error.status >= 500;
}

/**
 * What the open dialog shows before any press: the booking may change under
 * the Admin (another Admin, a check-in). A cancelled booking is already
 * cancelled, never the X2 `not_confirmed` text.
 */
export function openCancelOutcome(booking: BookingDetail): SettledCancelOutcome {
  if (booking.status === "cancelled") return { kind: "alreadyCancelled" };
  if (booking.adminCancel.allowed) return null;
  return { kind: "refused", reason: booking.adminCancel.reason };
}

/**
 * What the dialog shows once a cancel attempt settled, judged from the
 * booking as reloaded after it (the mutation refetches it after any answer),
 * not from the answer alone: a cancel can commit and still answer an error.
 * A cancelled booking is done when the answer was a success or was lost on
 * the way (5xx, network: the refund and the email were written in the same
 * transaction); after a 4xx (a 409 refusal) the cancel was someone else's,
 * so it is already cancelled. A booking that no longer allows the cancel is
 * refused with its X2 reason; otherwise the error decides.
 */
export function settledCancelOutcome(
  booking: BookingDetail,
  error: ApiError | null,
): SettledCancelOutcome {
  if (booking.status === "cancelled") {
    return error === null || answerLost(error)
      ? { kind: "done", refund: booking.refund?.amount ?? booking.total }
      : { kind: "alreadyCancelled" };
  }
  const fromError = error ? cancelErrorOutcome(error) : null;
  if (!booking.adminCancel.allowed) {
    const reason =
      booking.adminCancel.reason ?? (fromError?.kind === "refused" ? fromError.reason : null);
    return { kind: "refused", reason };
  }
  return fromError;
}
