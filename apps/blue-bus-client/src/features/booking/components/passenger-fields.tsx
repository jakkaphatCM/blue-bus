"use client";

import { useTranslations } from "next-intl";
import { useId, type ReactNode } from "react";
import { useFormContext, useWatch } from "react-hook-form";
import { TextField } from "@/components/text-field";
import { useErrorText } from "@/hooks/use-error-text";
import { DESKTOP_MEDIA, useMediaQuery } from "@/hooks/use-media-query";
import { cn } from "@/lib/utils";
import { passengerPath } from "../utils/checkout-state";
import { filterIdNumber } from "../utils/input-filters";
import type { CheckoutParsed, CheckoutValues } from "../utils/passenger-schema";
import { IdDocToggle } from "./id-doc-toggle";
import { useLegSeatTexts } from "./passenger-list";
import { SeatChip } from "./seat-chip";

export interface PassengerFieldsProps {
  index: number;
  /** This passenger's seat on each leg. */
  seatNos: string[];
}

/**
 * One passenger. Mobile: a card with the heading and seat chip, the name, and
 * the document type over its number (M1). From lg the card turns into a block
 * of the shared passengers card: the name labelled with the seat, then type
 * and number side by side (D1).
 */
export function PassengerFields({ index, seatNos }: PassengerFieldsProps) {
  const t = useTranslations("booking");
  const { fieldError } = useErrorText();
  const desktop = useMediaQuery(DESKTOP_MEDIA);
  const {
    register,
    control,
    trigger,
    getValues,
    setValue,
    getFieldState,
    formState: { errors },
  } = useFormContext<CheckoutValues, unknown, CheckoutParsed>();
  const headingId = useId();
  const docLabelId = useId();
  const idType = useWatch({ control, name: passengerPath(index, "idType") });
  const numberPath = passengerPath(index, "idNumber");
  const nameError = errors.passengers?.[index]?.fullName;
  const numberError = errors.passengers?.[index]?.idNumber;
  const n = index + 1;
  const seats = useLegSeatTexts()(seatNos).join(" · ");
  const passport = idType === "passport";

  const nameText =
    nameError?.message === "REQUIRED"
      ? t("fieldErrors.nameRequired")
      : fieldError("fullName", nameError);
  const numberRegistration = register(numberPath);
  const numberText =
    numberError?.message === "INVALID_ID_NUMBER"
      ? t(passport ? "fieldErrors.passportInvalid" : "fieldErrors.nationalIdInvalid")
      : fieldError("idNumber", numberError);
  const numberLabel = passport ? t("passportNumber") : t("nationalIdNumber");
  // Mobile has no visible label over the number, so its placeholder names it.
  const numberPlaceholder = desktop ? (passport ? t("passportExample") : undefined) : numberLabel;

  return (
    <div
      role="group"
      aria-labelledby={headingId}
      className={cn(
        "flex flex-col gap-3 rounded-card border border-line bg-surface p-4",
        "lg:rounded-none lg:border-0 lg:bg-transparent lg:p-0",
        index > 0 && "lg:border-t lg:border-line lg:pt-3",
      )}
    >
      <div className="flex items-center justify-between gap-3 lg:hidden">
        <h3 id={headingId} className="text-base font-semibold">
          {t("passengerN", { n })}
        </h3>
        <SeatChip seatNo={seats} />
      </div>
      <TextField
        id={`checkout-name-${String(index)}`}
        field={`passengers.${String(index)}.fullName`}
        type="text"
        autoComplete={index === 0 ? "name" : "off"}
        maxLength={100}
        placeholder={t("fullNamePlaceholder")}
        label={
          <>
            <span className="lg:hidden">{t("fullName")}</span>
            <span className="hidden lg:inline">
              {t.rich("passengerSeat", {
                n,
                seat: seats,
                chip: (chunks: ReactNode) => (
                  <span className="rounded-lg bg-brand-subtle px-2 py-0.5 text-sm font-semibold text-brand-subtle-foreground">
                    {chunks}
                  </span>
                ),
              })}
              {/* The visible desktop label names the seat; this names the field. */}
              <span className="sr-only"> · {t("fullName")}</span>
            </span>
          </>
        }
        error={nameText}
        {...register(passengerPath(index, "fullName"))}
      />
      <div className="flex flex-col gap-1.5 lg:grid lg:grid-cols-2 lg:gap-3">
        <div className="flex flex-col gap-1.5">
          <span id={docLabelId} className="text-sm font-medium">
            <span className="lg:hidden">{t("idDocument")}</span>
            <span className="hidden lg:inline">{t("idType")}</span>
          </span>
          <IdDocToggle
            labelledBy={docLabelId}
            testIdPrefix={`checkout-idtype-${String(index)}`}
            registration={register(passengerPath(index, "idType"), {
              // The number's rule depends on the type: re-apply the new type's
              // filter to what is typed, then re-check a number marked wrong.
              onChange: (e: { target: { value: unknown } }) => {
                const type = e.target.value === "passport" ? "passport" : "national_id";
                const current = getValues(numberPath);
                const filtered = filterIdNumber(type, current);
                if (filtered !== current) setValue(numberPath, filtered);
                if (getFieldState(numberPath).invalid) void trigger(numberPath);
              },
            })}
          />
        </div>
        <TextField
          id={`checkout-idnumber-${String(index)}`}
          field={numberPath}
          type="text"
          inputMode={passport ? "text" : "numeric"}
          autoCapitalize={passport ? "characters" : "off"}
          autoComplete="off"
          maxLength={passport ? 12 : 17}
          spellCheck={false}
          label={numberLabel}
          labelClassName="max-lg:sr-only"
          placeholder={numberPlaceholder}
          error={numberText}
          {...numberRegistration}
          onChange={(e) => {
            const type = passport ? "passport" : "national_id";
            const filtered = filterIdNumber(type, e.target.value);
            if (filtered !== e.target.value) e.target.value = filtered;
            return numberRegistration.onChange(e);
          }}
        />
      </div>
    </div>
  );
}
