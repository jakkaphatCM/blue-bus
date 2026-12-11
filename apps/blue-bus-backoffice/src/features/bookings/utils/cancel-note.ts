import type { ApiError } from "@/lib/api-error";
import { ADMIN_CANCEL_REASONS, NOTE_MAX, type AdminCancelReason } from "../types";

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
