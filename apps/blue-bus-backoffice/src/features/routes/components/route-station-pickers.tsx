"use client";

import { useLocale, useTranslations } from "next-intl";
import { useMemo, type Ref } from "react";
import { Dropdown } from "@/components/dropdown";
import { fieldErrorMessageKey } from "@/features/auth";
import type { Locale } from "@/lib/format-date";
import { stationOptions, type PickerStation, type RouteField } from "../utils/route-form";

export interface RouteStationPickersProps {
  /** Active stations; a `current` inactive end is shown with "(ปิดใช้งาน)". */
  stations: readonly PickerStation[];
  originId: string;
  destinationId: string;
  /** `fieldErrors.*` code shown under each picker. */
  errors: Partial<Record<RouteField, string | undefined>>;
  disabled: boolean;
  onChange: (field: RouteField, value: string) => void;
  /** The origin picker, focused when the dialog opens. */
  originRef?: Ref<HTMLButtonElement>;
}

function Picker({
  field,
  label,
  value,
  error,
  options,
  disabled,
  onChange,
  pickerRef,
}: {
  field: RouteField;
  label: string;
  value: string;
  error: string | undefined;
  options: ReturnType<typeof stationOptions>;
  disabled: boolean;
  onChange: (value: string) => void;
  pickerRef?: Ref<HTMLButtonElement>;
}) {
  const t = useTranslations("routes.form");
  const tRoot = useTranslations();
  const id = `route-${field}`;
  const errorId = `${id}-error`;
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="text-sm font-semibold">
        {label}
      </label>
      <Dropdown
        id={id}
        data-testid={field === "originId" ? "route-origin" : "route-destination"}
        value={value}
        options={options}
        placeholder={t("choose")}
        disabled={disabled}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? errorId : undefined}
        onChange={onChange}
        ref={pickerRef}
      />
      {error ? (
        <p
          id={errorId}
          role="alert"
          data-testid={`field-error-${field}`}
          className="text-caption text-danger"
        >
          {tRoot(fieldErrorMessageKey(error))}
        </p>
      ) : null}
    </div>
  );
}

/** Origin and destination: the active stations (plus an inactive current end), grouped by province. */
export function RouteStationPickers({
  stations,
  originId,
  destinationId,
  errors,
  disabled,
  onChange,
  originRef,
}: RouteStationPickersProps) {
  const t = useTranslations("routes.form");
  const locale = useLocale() as Locale;
  const inactiveSuffix = t("inactiveSuffix");
  const options = useMemo(
    () => stationOptions(stations, locale, inactiveSuffix),
    [stations, locale, inactiveSuffix],
  );
  return (
    <>
      <Picker
        field="originId"
        label={t("origin")}
        value={originId}
        error={errors.originId}
        options={options}
        disabled={disabled}
        onChange={(v) => {
          onChange("originId", v);
        }}
        pickerRef={originRef}
      />
      <Picker
        field="destinationId"
        label={t("destination")}
        value={destinationId}
        error={errors.destinationId}
        options={options}
        disabled={disabled}
        onChange={(v) => {
          onChange("destinationId", v);
        }}
      />
    </>
  );
}
