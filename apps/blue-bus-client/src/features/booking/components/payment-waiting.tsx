"use client";

import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";

export interface PaymentWaitingProps {
  /** Formatted amount of the pending attempt. */
  amount: string;
  /** M2b: the result was asked to arrive after the deadline, around this "HH:mm". */
  lateAt?: string;
  className?: string;
}

/**
 * M2/D2 (M2b with `lateAt`): the attempt is accepted and the page polls for
 * its result. The page announces the wait in its own live region, so this
 * card is not live itself.
 */
export function PaymentWaiting({ amount, lateAt, className }: PaymentWaitingProps) {
  const t = useTranslations("payment");
  return (
    <section
      data-testid="payment-waiting"
      data-late={lateAt ? "true" : undefined}
      className={cn(
        "flex flex-col items-center gap-3.5 rounded-card border border-line bg-surface px-5 py-7 text-center lg:px-8 lg:py-12",
        className,
      )}
    >
      <span
        aria-hidden="true"
        className="size-11 animate-spin rounded-full border-4 border-brand-subtle border-t-brand motion-reduce:animate-none"
      />
      <h2 className="text-lg font-semibold lg:text-xl">{t("waitingTitle")}</h2>
      <p className="max-w-110 text-sm leading-relaxed text-muted">
        {lateAt ? t("lateNote", { time: lateAt }) : t("waitingBody", { amount })}
      </p>
    </section>
  );
}
