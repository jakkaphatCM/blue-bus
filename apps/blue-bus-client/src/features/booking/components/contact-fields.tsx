"use client";

import { useTranslations } from "next-intl";
import { useId } from "react";
import { useFormContext } from "react-hook-form";
import { TextField } from "@/components/text-field";
import { useErrorText } from "@/hooks/use-error-text";
import { filterPhone } from "../utils/input-filters";
import type { CheckoutParsed, CheckoutValues } from "../utils/passenger-schema";

/** One phone and one email for the booking (M1: stacked; D1: side by side). */
export function ContactFields() {
  const t = useTranslations("booking");
  const { fieldError } = useErrorText();
  const headingId = useId();
  const {
    register,
    formState: { errors },
  } = useFormContext<CheckoutValues, unknown, CheckoutParsed>();
  const phoneRegistration = register("contact.phone");
  return (
    <section
      aria-labelledby={headingId}
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <h2 id={headingId} className="text-base font-semibold">
        {t("contact")}
      </h2>
      <p className="-mt-1.5 text-caption text-muted">{t("contactHint")}</p>
      <div className="flex flex-col gap-3 lg:grid lg:grid-cols-2">
        <TextField
          id="checkout-phone"
          field="contact.phone"
          type="tel"
          inputMode="tel"
          autoComplete="tel"
          maxLength={12}
          label={t("phone")}
          error={fieldError("phone", errors.contact?.phone)}
          {...phoneRegistration}
          onChange={(e) => {
            const filtered = filterPhone(e.target.value);
            if (filtered !== e.target.value) e.target.value = filtered;
            return phoneRegistration.onChange(e);
          }}
        />
        <TextField
          id="checkout-email"
          field="contact.email"
          type="email"
          autoComplete="email"
          maxLength={254}
          label={t("email")}
          error={fieldError("email", errors.contact?.email)}
          {...register("contact.email")}
        />
      </div>
    </section>
  );
}
