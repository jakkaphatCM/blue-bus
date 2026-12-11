import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import type { BookingStatus, PaymentStatus } from "../types";
import { BOOKING_STATUS_KEY, PAYMENT_STATUS_KEY } from "../utils/labels";

type Tone = "ok" | "warn" | "danger" | "info" | "muted";

const TONE: Record<Tone, string> = {
  ok: "border-success-border bg-success-subtle text-success-foreground",
  warn: "border-warn-border bg-warn-subtle text-warn-foreground",
  danger: "border-danger-border bg-danger-subtle text-danger-foreground",
  info: "border-brand/30 bg-brand-subtle text-brand-subtle-foreground",
  muted: "border-divider bg-page text-muted",
};

const BOOKING_TONE: Record<BookingStatus, Tone> = {
  pending_payment: "warn",
  confirmed: "ok",
  travelled: "info",
  cancelled: "danger",
  expired: "muted",
};

const PAYMENT_TONE: Record<PaymentStatus, Tone> = {
  pending: "warn",
  failed: "danger",
  succeeded: "ok",
  refund_required: "warn",
  refunded: "info",
  expired: "muted",
};

const BADGE =
  "inline-flex items-center rounded-full border px-2.5 py-0.5 text-caption font-semibold whitespace-nowrap";

export function BookingStatusBadge({ status }: { status: BookingStatus }) {
  const t = useTranslations("bookings");
  return (
    <span data-testid="booking-status" className={cn(BADGE, TONE[BOOKING_TONE[status]])}>
      {t(BOOKING_STATUS_KEY[status])}
    </span>
  );
}

/** `long` spells the status out for the booking page header ("ชำระเงินสำเร็จ"). */
export function PaymentStatusBadge({
  status,
  long = false,
}: {
  status: PaymentStatus;
  long?: boolean;
}) {
  const t = useTranslations("bookings");
  return (
    <span data-testid="booking-payment" className={cn(BADGE, TONE[PAYMENT_TONE[status]])}>
      {long ? t(`detail.paymentLong.${status}`) : t(PAYMENT_STATUS_KEY[status])}
    </span>
  );
}

/** "มีคำขอยกเลิก": the booking has a cancellation request waiting for an Admin. */
export function PendingRequestTag() {
  const t = useTranslations("bookings");
  return (
    <span
      data-testid="booking-pending-request"
      className="inline-flex items-center gap-1.5 text-caption font-semibold text-warn-foreground"
    >
      <span aria-hidden="true" className="size-2 rounded-full bg-pending" />
      {t("pendingRequest")}
    </span>
  );
}

/** A cancelled or expired booking reads muted in the list. */
export function isMutedStatus(status: BookingStatus): boolean {
  return status === "cancelled" || status === "expired";
}
