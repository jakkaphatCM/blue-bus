"use client";

import { useTranslations } from "next-intl";
import { useId } from "react";
import { useFormState, useWatch, type UseFormReturn } from "react-hook-form";
import { useErrorText } from "@/hooks/use-error-text";
import { cn } from "@/lib/utils";
import {
  FAILURE_REASONS,
  type CreatePaymentBody,
  type PaymentFormValues,
} from "../utils/payment-form";

const OUTCOMES = ["success", "failure"] as const;

const OPTION = cn(
  "flex min-h-field cursor-pointer items-center gap-3 rounded-field border border-line-strong bg-surface px-3.5 text-base",
  "has-checked:border-brand has-checked:bg-brand-subtle/40 has-checked:ring-1 has-checked:ring-brand has-checked:ring-inset",
  "has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-brand",
  "has-disabled:cursor-not-allowed has-disabled:opacity-60",
);

export type PaymentForm = UseFormReturn<PaymentFormValues, unknown, CreatePaymentBody>;

export interface SimulatorFormProps {
  /** The form id; the pay button outside the card submits it with `form={id}`. */
  id: string;
  form: PaymentForm;
  onSubmit: (body: CreatePaymentBody) => void;
  /** While a submit is in flight. */
  disabled?: boolean;
  className?: string;
}

/**
 * The simulated gateway's controls (M1/D1, M1b): the outcome, a reason for a
 * failure, and the two demo switches. The pay button lives outside the card.
 */
export function SimulatorForm({
  id,
  form,
  onSubmit,
  disabled = false,
  className,
}: SimulatorFormProps) {
  const t = useTranslations("payment");
  const { fieldError } = useErrorText();
  const reasonId = useId();
  const reasonErrorId = useId();
  const duplicateHintId = useId();
  const lateHintId = useId();
  const { register, control, handleSubmit } = form;
  const outcome = useWatch({ control, name: "outcome" });
  const { errors } = useFormState({ control, name: "failureReason" });
  const reasonError = fieldError("failureReason", errors.failureReason);

  return (
    <form
      id={id}
      noValidate
      data-testid="pay-form"
      onSubmit={(e) => void handleSubmit(onSubmit)(e)}
      className={cn(
        "flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5",
        className,
      )}
    >
      <fieldset disabled={disabled} className="flex flex-col gap-3">
        <legend className="mb-3 text-base font-semibold">{t("outcomeTitle")}</legend>
        <div className="flex flex-col gap-2.5">
          {OUTCOMES.map((value) => (
            <label key={value} data-testid={`pay-outcome-${value}`} className={OPTION}>
              <input
                type="radio"
                value={value}
                className="size-5 flex-none accent-brand focus-visible:outline-none"
                {...register("outcome")}
              />
              {t(`outcome.${value}`)}
            </label>
          ))}
        </div>
        {outcome === "failure" ? (
          <div className="flex flex-col gap-1.5">
            <label htmlFor={reasonId} className="text-sm font-medium">
              {t("reasonTitle")}
            </label>
            <div className="relative">
              <select
                id={reasonId}
                data-testid="pay-reason"
                aria-invalid={reasonError ? true : undefined}
                aria-describedby={reasonError ? reasonErrorId : undefined}
                className={cn(
                  "h-field w-full cursor-pointer appearance-none rounded-field border border-line-strong bg-surface pr-10 pl-3.5 text-base text-ink",
                  "focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand",
                  reasonError && "border-danger-strong",
                )}
                {...register("failureReason")}
              >
                {/* Selected at first (the form's reason is undefined), so a
                    failure without a choice gets REQUIRED. */}
                <option value="">{t("reasonPlaceholder")}</option>
                {FAILURE_REASONS.map((reason) => (
                  <option key={reason} value={reason}>
                    {t(`reason.${reason}`)}
                  </option>
                ))}
              </select>
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                aria-hidden="true"
                className="pointer-events-none absolute top-1/2 right-3.5 size-4 -translate-y-1/2 text-muted"
              >
                <path d="m6 9 6 6 6-6" />
              </svg>
            </div>
            {reasonError ? (
              <p
                id={reasonErrorId}
                data-testid="field-error-failureReason"
                className="text-caption text-danger"
              >
                {reasonError}
              </p>
            ) : null}
          </div>
        ) : null}
      </fieldset>
      <div className="h-px bg-line" />
      <fieldset disabled={disabled} className="flex flex-col gap-1">
        <legend className="mb-3 text-lead font-semibold">{t("demoTitle")}</legend>
        <label className="flex min-h-touch cursor-pointer items-start gap-3 text-lead has-disabled:cursor-not-allowed">
          <input
            type="checkbox"
            data-testid="pay-duplicate"
            aria-describedby={duplicateHintId}
            className="mt-0.5 size-5 flex-none accent-brand"
            {...register("duplicateCallback")}
          />
          <span className="flex flex-col">
            <span>{t("duplicate")}</span>
            <span id={duplicateHintId} className="text-caption text-muted">
              {t("duplicateHint")}
            </span>
          </span>
        </label>
        <label className="flex min-h-touch cursor-pointer items-start gap-3 text-lead has-disabled:cursor-not-allowed">
          <input
            type="checkbox"
            data-testid="pay-late"
            aria-describedby={lateHintId}
            className="mt-0.5 size-5 flex-none accent-brand"
            {...register("lateCallback")}
          />
          <span className="flex flex-col">
            <span>{t("late")}</span>
            <span id={lateHintId} className="text-caption text-muted">
              {t("lateHint")}
            </span>
          </span>
        </label>
      </fieldset>
    </form>
  );
}
