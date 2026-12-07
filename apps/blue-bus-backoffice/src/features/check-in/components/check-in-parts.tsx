"use client";

import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import type { CheckInRecord } from "../types";
import type { VerdictTone } from "../utils/verdict";

/** The verdict card's single tone definition (mockup `.vd`): border, title colour, solid icon. */
export const TONE_CLASS: Record<VerdictTone, { border: string; title: string; icon: string }> = {
  ok: { border: "border-verdict-ok", title: "text-success-foreground", icon: "bg-verdict-ok" },
  info: {
    border: "border-verdict-info-border",
    title: "text-brand-subtle-foreground",
    icon: "bg-verdict-info",
  },
  warn: {
    border: "border-verdict-warn",
    title: "text-pending-foreground",
    icon: "bg-verdict-warn",
  },
  muted: { border: "border-line-strong", title: "text-ink-soft", icon: "bg-verdict-muted" },
  danger: {
    border: "border-verdict-danger",
    title: "text-danger-foreground",
    icon: "bg-verdict-danger",
  },
};

/**
 * The mockup's small button (`.btn.sm`): 32px tall, with a 44px tap area kept by an
 * invisible pseudo-element, so rows stay compact without shrinking the touch target.
 */
export const SMALL_BUTTON =
  "relative min-h-8 min-w-0 px-2.5 py-1 text-caption font-semibold before:absolute before:inset-x-0 before:-inset-y-1.5";

/** The staff name, or "คุณ" when the viewer did the check-in; plus the method label. */
export function useWho() {
  const t = useTranslations("checkIn");
  return {
    staff: (r: Pick<CheckInRecord, "staffId" | "staffName">, viewerId: string) =>
      r.staffId === viewerId ? t("you") : r.staffName,
    method: (m: CheckInRecord["method"]) => t(`method.${m}`),
  };
}

/** A seat chip; green once the ticket is checked in. */
export function SeatChip({ seatNo, checkedIn }: { seatNo: string; checkedIn: boolean }) {
  return (
    <span
      data-checked-in={checkedIn}
      className={cn(
        "inline-flex min-w-10 items-center justify-center rounded-field border px-2 py-0.5 text-sm font-bold tabular-nums",
        checkedIn
          ? "border-success-border bg-success-subtle text-success-foreground"
          : "border-line-strong bg-surface text-ink",
      )}
    >
      {seatNo}
    </span>
  );
}

export function CancelledLaterChip({ short = false }: { short?: boolean }) {
  const t = useTranslations("checkIn");
  return (
    <span
      data-testid="booking-cancelled-later"
      className="inline-flex items-center rounded-full border border-danger-border bg-danger-subtle px-2.5 py-0.5 text-caption font-semibold whitespace-nowrap text-danger-foreground"
    >
      {short ? t("cancelledLaterShort") : t("bookingCancelledLater")}
    </span>
  );
}
