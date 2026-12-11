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
  /** The booking is cancelled: close and show X3 with the refunded amount. */
  | { kind: "done"; refund: string }
  | CancelErrorOutcome
  /** Nothing to show: the booking is still cancellable and no error came back. */
  | null;

/**
 * What the dialog shows once a cancel attempt settled, judged from the
 * booking as reloaded after it (the mutation refetches it after any answer),
 * not from the answer alone: a cancel can commit and still answer an error.
 * A cancelled booking is done (the refund and the email were written in the
 * same transaction); a booking that no longer allows the cancel is refused
 * with its X2 reason; otherwise the error decides.
 */
export function settledCancelOutcome(
  booking: BookingDetail,
  error: ApiError | null,
): SettledCancelOutcome {
  if (booking.status === "cancelled") {
    return { kind: "done", refund: booking.refund?.amount ?? booking.total };
  }
  const fromError = error ? cancelErrorOutcome(error) : null;
  if (!booking.adminCancel.allowed) {
    const reason =
      booking.adminCancel.reason ?? (fromError?.kind === "refused" ? fromError.reason : null);
    return { kind: "refused", reason };
  }
  return fromError;
}
