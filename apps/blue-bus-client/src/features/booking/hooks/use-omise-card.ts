"use client";

import { useLocale, useTranslations } from "next-intl";
import { useCallback, useEffect, useRef, useState } from "react";
import {
  isCardToken,
  isTestPublicKey,
  loadOmiseCard,
  loadOmiseScript,
  toSatang,
} from "../utils/omise";

/** Why the card could not be taken: a nonce that is not a card token, or Omise.js missing. */
export type CardProblem = "generic" | "unavailable";

export interface UseOmiseCardOptions {
  /** `NEXT_PUBLIC_OMISE_PUBLIC_KEY`; nothing opens without a `pkey_test_` key. */
  publicKey: string | undefined;
  /** The one-time card token from Omise's form. */
  onToken: (token: string) => void;
}

export interface OmiseCardControl {
  /** Opens Omise's card form for `amount` (the API's baht string). */
  open: (amount: string) => void;
  /** From the press until Omise's form closes or hands over a token (loading Omise.js included). */
  busy: boolean;
  problem: CardProblem | null;
}

/**
 * Omise's pre-built card form (OmiseCard): the card is entered in Omise's
 * iframe and only the token reaches `onToken`. One form at a time.
 */
export function useOmiseCard({ publicKey, onToken }: UseOmiseCardOptions): OmiseCardControl {
  const t = useTranslations();
  const locale = useLocale() === "th" ? "th" : "en";
  const frameLabel = t("common.appName");
  const submitLabel = t("payment.card.submitLabel");
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<CardProblem | null>(null);
  const busyRef = useRef(false);
  // The token goes to the latest callback, not the one of the render that
  // opened the form (the page's pay checks may have changed meanwhile).
  const onTokenRef = useRef(onToken);
  useEffect(() => {
    onTokenRef.current = onToken;
  });

  const testKey = isTestPublicKey(publicKey);
  // Fetch Omise.js early so the press does not wait for it; a failure here
  // is retried on the press.
  useEffect(() => {
    if (testKey) loadOmiseScript().catch(() => undefined);
  }, [testKey]);

  const setOpen = (next: boolean) => {
    busyRef.current = next;
    setBusy(next);
  };

  const open = useCallback(
    (amount: string) => {
      if (busyRef.current || !isTestPublicKey(publicKey)) return;
      setOpen(true);
      setProblem(null);
      void (async () => {
        try {
          const card = await loadOmiseCard({ publicKey, locale, frameLabel, submitLabel });
          card.open({
            amount: toSatang(amount),
            currency: "THB",
            defaultPaymentMethod: "credit_card",
            onCreateTokenSuccess: (nonce) => {
              // Free the button now: Omise may not report the close after a
              // token, and a failed payment must leave a way to try again.
              // The page's pay checks (a payment in flight) still block a
              // second submit.
              setOpen(false);
              if (isCardToken(nonce)) onTokenRef.current(nonce);
              else setProblem("generic");
            },
            onFormClosed: () => {
              setOpen(false);
            },
          });
        } catch {
          setProblem("unavailable");
          setOpen(false);
        }
      })();
    },
    [publicKey, locale, frameLabel, submitLabel],
  );

  return { open, busy, problem };
}
