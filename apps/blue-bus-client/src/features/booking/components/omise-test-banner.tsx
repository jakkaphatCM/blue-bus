"use client";

import { useTranslations } from "next-intl";

/**
 * Omise's test cards (data, not copy): any future expiry and any CVC work.
 * `result` names the payment message the card leads to.
 */
export const OMISE_TEST_CARDS = [
  { number: "4242 4242 4242 4242", result: "outcome.success" },
  { number: "4111 1111 1114 0011", result: "reason.insufficient_funds" },
] as const;

/** "โหมดทดสอบ Omise …" with the test cards: on top of the page like the simulator's (PAY-01). */
export function OmiseTestBanner() {
  const t = useTranslations("payment");
  return (
    <div
      data-testid="pay-test-banner"
      className="flex items-start gap-2.5 rounded-field border border-dashed border-sim-border bg-sim-subtle px-3.5 py-2.5 text-sm leading-normal text-sim-foreground"
    >
      <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
        className="mt-px size-5 flex-none"
      >
        <rect x="3" y="5" width="18" height="14" rx="2" />
        <path d="M3 10h18M7 15h4" />
      </svg>
      <div className="flex min-w-0 flex-col gap-1.5">
        <p>
          <b className="font-bold">{t("testBanner")}</b> {t("testBannerBody")}
        </p>
        <ul aria-label={t("testCardsLabel")} className="flex flex-col gap-0.5">
          {OMISE_TEST_CARDS.map((card) => (
            <li key={card.number} className="flex flex-wrap gap-x-2">
              <span className="font-semibold tracking-[0.04em] tabular-nums">{card.number}</span>
              <span>{t(card.result)}</span>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}
