"use client";

import { useTranslations } from "next-intl";
import { useId } from "react";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock } from "@/lib/bangkok-time";
import { cn } from "@/lib/utils";
import type { Payment, PaymentStatus } from "@/types/booking";
import { money } from "./price-lines";

const BADGE: Record<PaymentStatus, string> = {
  pending: "border-brand-subtle-border bg-brand-subtle text-brand-subtle-foreground",
  succeeded: "border-success-border bg-success-subtle text-success-foreground",
  failed: "border-danger-border bg-danger-subtle text-danger-foreground",
  expired: "border-divider bg-neutral-subtle text-muted",
  refund_required: "border-warn-border bg-warn-subtle text-warn-foreground",
  refunded: "border-divider bg-neutral-subtle text-muted",
};

export interface PaymentAttemptsProps {
  /** Newest first, as the API lists them. */
  payments: Payment[];
  className?: string;
}

/** "ประวัติการชำระ" (PAY-04): one row per attempt with its time, amount, reason and status. */
export function PaymentAttempts({ payments, className }: PaymentAttemptsProps) {
  const t = useTranslations("payment");
  const locale = useTimeLocale();
  const titleId = useId();
  if (payments.length === 0) return null;
  return (
    <section
      data-testid="payment-attempts"
      aria-labelledby={titleId}
      className={cn(
        "flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5",
        className,
      )}
    >
      <h2 id={titleId} className="text-lead font-semibold">
        {t("attemptsTitle")}
      </h2>
      <ul className="flex flex-col gap-2">
        {payments.map((p) => (
          <li
            key={p.id}
            data-testid="payment-attempt"
            data-status={p.status}
            className="flex items-center justify-between gap-3 text-sm"
          >
            <span className="flex flex-col">
              <span className="tabular-nums">
                {t("attemptLine", {
                  time: formatClock(p.createdAt, locale),
                  amount: money(p.amount),
                })}
              </span>
              {p.failureReason ? (
                <span className="text-caption text-muted">{t(`reason.${p.failureReason}`)}</span>
              ) : null}
              {(p.status === "refund_required" || p.status === "refunded") && p.resolvedAt ? (
                <span className="text-caption text-muted">
                  {t("resultArrived", { time: formatClock(p.resolvedAt, locale) })}
                </span>
              ) : null}
            </span>
            <span
              className={cn(
                "flex-none rounded-full border px-2.5 py-1 text-caption font-semibold",
                BADGE[p.status],
              )}
            >
              {t(`status.${p.status}`)}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
