"use client";

import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";

const STEPS = ["step1", "step2", "step3"] as const;

/**
 * The left column of the pay page with the Omise gateway, where the
 * simulator has its form: the card method (the only one offered), what
 * happens after pressing Pay, and that the card is entered in Omise's window.
 */
export function OmisePaymentMethod({ className }: { className?: string }) {
  const t = useTranslations("payment.method");
  const tCard = useTranslations("payment.card");
  return (
    <section
      data-testid="pay-method"
      aria-labelledby="pay-method-title"
      className={cn(
        "flex flex-col gap-4 rounded-card border border-line bg-surface p-4 lg:p-5",
        className,
      )}
    >
      <h2 id="pay-method-title" className="text-base font-semibold">
        {t("title")}
      </h2>
      <div className="flex items-center gap-3 rounded-field border-2 border-brand bg-brand-subtle px-3.5 py-3">
        <span className="flex size-10 flex-none items-center justify-center rounded-field bg-surface text-brand">
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
            className="size-5"
          >
            <rect x="3" y="5" width="18" height="14" rx="2" />
            <path d="M3 10h18M7 15h4" />
          </svg>
        </span>
        <div className="flex min-w-0 flex-1 flex-col">
          <p className="font-semibold">{t("card")}</p>
          <p className="text-caption text-muted">{t("cardHint")}</p>
        </div>
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2.5"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
          className="size-5 flex-none text-brand"
        >
          <path d="M5 12.5l4.5 4.5L19 7.5" />
        </svg>
      </div>
      <ol className="flex flex-col gap-2.5">
        {STEPS.map((key, i) => (
          <li key={key} className="flex items-start gap-3 text-sm">
            <span
              aria-hidden="true"
              className="flex size-6 flex-none items-center justify-center rounded-full bg-neutral-subtle text-caption font-semibold text-muted"
            >
              {i + 1}
            </span>
            <span className="pt-0.5">{t(key)}</span>
          </li>
        ))}
      </ol>
      <p className="flex items-start gap-2 border-t border-line pt-3.5 text-caption text-muted">
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
          className="mt-px size-4 flex-none text-success-foreground"
        >
          <path d="M12 3l7 3v5c0 4.5-3 8.5-7 10-4-1.5-7-5.5-7-10V6l7-3z" />
          <path d="M9 12l2 2 4-4" />
        </svg>
        <span>{tCard("secureNote")}</span>
      </p>
    </section>
  );
}
