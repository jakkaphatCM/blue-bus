import { z } from "zod";
import { type ApiError } from "@/lib/api-error";
import { clockOffsetMs } from "@/lib/countdown";
import { errorMessageKey } from "@/lib/error-messages";
import type {
  Booking,
  CancellationReason,
  CancellationRequest,
  CancellationRequestReason,
} from "@/types/booking";

/** The API's now: the booking's `serverTime` plus the time since it arrived (device clock). */
export function serverNowMs(booking: Booking, receivedAt: number, nowMs = Date.now()): number {
  return nowMs + clockOffsetMs(booking.serverTime, receivedAt);
}

export type CancellationCard =
  | { view: "hidden" }
  | { view: "request"; deadline: string }
  | { view: "pending"; request: CancellationRequest; withdrawNeedsConfirm: boolean }
  | { view: "rejected"; request: CancellationRequest }
  | {
      view: "blocked";
      reason: "past_cutoff" | "past_cutoff_at_booking" | "departed" | "checked_in" | "lapsed";
    }
  | { view: "unpaid"; awaiting: boolean };

const HIDDEN: CancellationCard = { view: "hidden" };

/** What the booking page's cancellation card shows, judged against the server's clock. */
export function cancellationCard(booking: Booking, serverNow: number): CancellationCard {
  const c = booking.cancellation;
  if (booking.status !== "pending_payment" && booking.status !== "confirmed") return HIDDEN;
  if (c.kind === null) return HIDDEN;
  if (c.kind === "cancel") return { view: "unpaid", awaiting: c.reason === "payment_in_progress" };

  // A withdrawn request is as good as none.
  const request = c.request?.status === "withdrawn" ? null : c.request;
  const deadlineMs = Date.parse(c.requestDeadline);
  const pastDeadline = serverNow >= deadlineMs;

  if (c.reason === "checked_in") return { view: "blocked", reason: "checked_in" };
  if (request?.status === "lapsed") return { view: "blocked", reason: "lapsed" };
  if (c.reason === "departed") return { view: "blocked", reason: "departed" };
  if (request && (request.status === "rejected" || c.reason === "request_rejected")) {
    return { view: "rejected", request };
  }
  if (request?.status === "pending") {
    return { view: "pending", request, withdrawNeedsConfirm: pastDeadline };
  }
  if (c.reason === "past_cutoff" || (c.allowed && pastDeadline)) {
    const bookedInside =
      booking.confirmedAt !== null && Date.parse(booking.confirmedAt) >= deadlineMs;
    return { view: "blocked", reason: bookedInside ? "past_cutoff_at_booking" : "past_cutoff" };
  }
  if (c.allowed) return { view: "request", deadline: c.deadline ?? c.requestDeadline };
  return HIDDEN;
}

export type CancelledNotice = "approved" | "customer" | "replaced" | "admin";

const NOTICE: Record<CancellationReason, CancelledNotice> = {
  request_approved: "approved",
  customer: "customer",
  replaced: "replaced",
  admin: "admin",
};

/** Which banner a cancelled booking shows. */
export function cancelledNotice(booking: Booking): CancelledNotice | null {
  return booking.cancellationReason === null ? null : NOTICE[booking.cancellationReason];
}

/** C11: an unpaid booking whose request cut-off has passed cannot be cancelled once paid. */
export function showsPayWarning(booking: Booking, serverNow: number): boolean {
  return (
    booking.status === "pending_payment" &&
    serverNow >= Date.parse(booking.cancellation.requestDeadline)
  );
}

export const CANCELLATION_REASONS: readonly CancellationRequestReason[] = [
  "change_of_plans",
  "illness_emergency",
  "wrong_booking",
  "other",
];

export const NOTE_MAX = 500;

/** Characters as the API counts them: code points (runes), not UTF-16 units. */
export function noteLength(note: string): number {
  return Array.from(note).length;
}

export const cancellationRequestSchema = z
  .object({
    reason: z.enum(["change_of_plans", "illness_emergency", "wrong_booking", "other"], {
      error: "cancellation.form.reasonRequired",
    }),
    note: z
      .string()
      .trim()
      .refine((n) => noteLength(n) <= NOTE_MAX, "cancellation.form.noteTooLong"),
  })
  .superRefine((v, ctx) => {
    if (v.reason === "other" && v.note === "") {
      ctx.addIssue({
        code: "custom",
        path: ["note"],
        message: "cancellation.form.noteRequired",
      });
    }
  });

export type CancellationRequestValues = z.input<typeof cancellationRequestSchema>;

export interface CancellationErrorAction {
  /** Reload the booking: what the dialog offered is out of date. */
  refetch: boolean;
  messageKey: string | null;
}

/** What a failed cancellation call means: refetch for the 409s, and which message to show. */
export function cancellationErrorAction(error: ApiError): CancellationErrorAction {
  switch (error.code) {
    case "CANCELLATION_REQUEST_EXISTS":
      return { refetch: true, messageKey: null };
    case "CANCELLATION_NOT_ALLOWED": {
      const reason = error.fields.find((f) => f.code === "CANCELLATION_BLOCKED")?.params?.reason;
      return {
        refetch: true,
        messageKey:
          typeof reason === "string" && reason !== ""
            ? `cancellation.blocked.${reason}`
            : errorMessageKey("CANCELLATION_NOT_ALLOWED"),
      };
    }
    case "CANCELLATION_REQUEST_NOT_PENDING":
    case "PAYMENT_IN_PROGRESS":
      return { refetch: true, messageKey: errorMessageKey(error.code) };
    default:
      return { refetch: false, messageKey: errorMessageKey(error.code) };
  }
}
