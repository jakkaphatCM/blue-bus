"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";
import { Controller, useForm, type ControllerRenderProps } from "react-hook-form";
import { Alert } from "@/components/alert";
import { TextField } from "@/components/text-field";
import { useErrorText } from "@/hooks/use-error-text";
import { cn } from "@/lib/utils";
import {
  cardFormSchema,
  formatCardNumber,
  formatCvc,
  formatExpiry,
  type CardFormValues,
} from "../utils/payment-form";
import {
  CardTokenError,
  createCardToken,
  isTestPublicKey,
  loadOmise,
  type CardInput,
} from "../utils/omise";

const CARD = "flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5";

/**
 * Omise's test cards (data, not copy): any future expiry and any CVC work.
 * `result` names the payment message the card leads to.
 */
export const OMISE_TEST_CARDS = [
  { number: "4242 4242 4242 4242", result: "outcome.success" },
  { number: "4111 1111 1114 0011", result: "reason.insufficient_funds" },
] as const;

/** Longest cardholder name the field takes. */
const NAME_MAX = 50;

const EMPTY: CardFormValues = { name: "", number: "", expiry: "", cvc: "" };

/** Omise `response.code`s the form explains; anything else reads as generic. */
const KNOWN_TOKEN_ERRORS = new Set([
  "invalid_card",
  "invalid_security_code",
  "invalid_expiration_date",
]);

type TokenProblem =
  "invalid_card" | "invalid_security_code" | "invalid_expiration_date" | "generic" | "unavailable";

/** A Controller field as input props, without `name` (Omise guidance: no named card inputs). */
function bind<K extends keyof CardFormValues>(field: ControllerRenderProps<CardFormValues, K>) {
  const { value, onChange, onBlur, ref, disabled } = field;
  return { value, onChange, onBlur, ref, disabled };
}

function tokenProblem(error: unknown): TokenProblem {
  if (!(error instanceof CardTokenError)) return "unavailable";
  return KNOWN_TOKEN_ERRORS.has(error.code) ? (error.code as TokenProblem) : "generic";
}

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

export interface OmiseCardFormProps {
  /** The form id; the pay button outside the card submits it with `form={id}`. */
  id: string;
  /** `NEXT_PUBLIC_OMISE_PUBLIC_KEY`; only a `pkey_test_` key shows the form. */
  publicKey: string | undefined;
  /** The one-time card token, after Omise.js accepted the card. */
  onToken: (token: string) => void;
  /** While the card is being tokenized. */
  onBusyChange?: (busy: boolean) => void;
  /** While a payment request is in flight. */
  disabled?: boolean;
  className?: string;
}

/**
 * The Omise card form (design D3): tokenized in the browser by Omise.js, so
 * the card never reaches our API. The inputs carry no `name` (Omise
 * guidance). Without a test key it shows a config error and nothing to submit.
 */
export function OmiseCardForm({ publicKey, className, ...rest }: OmiseCardFormProps) {
  const t = useTranslations("payment.card");
  if (!isTestPublicKey(publicKey)) {
    return (
      <section aria-label={t("title")} className={cn(CARD, className)}>
        <Alert tone="error" data-testid="card-config-error">
          {t("configError")}
        </Alert>
      </section>
    );
  }
  return <CardForm publicKey={publicKey} className={className} {...rest} />;
}

function CardForm({
  id,
  publicKey,
  onToken,
  onBusyChange,
  disabled = false,
  className,
}: OmiseCardFormProps & { publicKey: string }) {
  const t = useTranslations("payment.card");
  const { fieldError } = useErrorText();
  const form = useForm<CardFormValues, unknown, CardInput>({
    resolver: zodResolver(cardFormSchema),
    defaultValues: EMPTY,
  });
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<TokenProblem | null>(null);
  const busyRef = useRef(false);
  // The token goes to the latest callbacks, not the ones of the render that
  // started tokenizing (the page's pay checks may have changed meanwhile).
  const callbacks = useRef({ onToken, onBusyChange });
  useEffect(() => {
    callbacks.current = { onToken, onBusyChange };
  });

  // Fetch Omise.js early so the first submit does not wait for it; a failure
  // here is retried on submit.
  useEffect(() => {
    loadOmise(publicKey).catch(() => undefined);
  }, [publicKey]);

  const setTokenizing = (next: boolean) => {
    busyRef.current = next;
    setBusy(next);
    callbacks.current.onBusyChange?.(next);
  };

  const onValid = async (card: CardInput) => {
    if (busyRef.current) return;
    setProblem(null);
    setTokenizing(true);
    let token: string;
    try {
      token = await createCardToken(await loadOmise(publicKey), card);
    } catch (error) {
      setProblem(tokenProblem(error));
      setTokenizing(false);
      return;
    }
    setTokenizing(false);
    callbacks.current.onToken(token);
  };

  const err = (field: keyof CardFormValues) => fieldError(field, form.formState.errors[field]);

  return (
    <form
      id={id}
      noValidate
      data-testid="card-form"
      onSubmit={(e) => void form.handleSubmit(onValid)(e)}
      className={cn(CARD, className)}
    >
      <fieldset disabled={disabled || busy} className="flex flex-col gap-3">
        <legend className="mb-3 text-base font-semibold">{t("title")}</legend>
        {problem ? (
          <Alert tone="error" data-testid="card-error" data-code={problem}>
            {t(`error.${problem}`)}
          </Alert>
        ) : null}
        {/* Controller, not register: register would add a `name` attribute. */}
        <Controller
          control={form.control}
          name="name"
          render={({ field }) => (
            <TextField
              {...bind(field)}
              id={`${id}-name`}
              field="name"
              label={t("name")}
              error={err("name")}
              autoComplete="cc-name"
              maxLength={NAME_MAX}
              autoCapitalize="characters"
              spellCheck={false}
            />
          )}
        />
        <Controller
          control={form.control}
          name="number"
          render={({ field }) => (
            <TextField
              {...bind(field)}
              onChange={(e) => {
                field.onChange(formatCardNumber(e.target.value));
              }}
              id={`${id}-number`}
              field="number"
              label={t("number")}
              error={err("number")}
              autoComplete="cc-number"
              inputMode="numeric"
              className="tracking-[0.04em] tabular-nums"
            />
          )}
        />
        <div className="grid grid-cols-2 gap-3">
          <Controller
            control={form.control}
            name="expiry"
            render={({ field }) => (
              <TextField
                {...bind(field)}
                onChange={(e) => {
                  field.onChange(formatExpiry(e.target.value));
                }}
                id={`${id}-expiry`}
                field="expiry"
                label={t("expiry")}
                error={err("expiry")}
                autoComplete="cc-exp"
                inputMode="numeric"
                className="tabular-nums"
              />
            )}
          />
          <Controller
            control={form.control}
            name="cvc"
            render={({ field }) => (
              <TextField
                {...bind(field)}
                onChange={(e) => {
                  field.onChange(formatCvc(e.target.value, form.getValues("number")));
                }}
                id={`${id}-cvc`}
                field="cvc"
                label={t("cvc")}
                error={err("cvc")}
                autoComplete="cc-csc"
                inputMode="numeric"
                className="tabular-nums"
              />
            )}
          />
        </div>
        <p className="text-caption text-muted">{t("secureNote")}</p>
      </fieldset>
    </form>
  );
}
