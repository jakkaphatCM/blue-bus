"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useLocale, useTranslations } from "next-intl";
import { useId, useMemo, useRef, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { TextField } from "@/components/text-field";
import { errorMessageKey, fieldErrorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import { useCreateStation, useUpdateStation } from "../api/use-stations";
import type { StationDetail } from "../types";
import {
  provinceOptions,
  STATION_ADDRESS_MAX,
  STATION_FIELDS,
  STATION_NAME_MAX,
  stationFormDefaults,
  stationFormSchema,
  stationSubmitErrors,
  stationUpdateBody,
  type StationField,
  type StationFormValues,
} from "../utils/station-form";
import { ProvinceCombobox } from "./province-combobox";
import { Spinner } from "./spinner";

export interface StationFormDialogProps {
  /** The station to edit; absent to create one. */
  station?: StationDetail;
  onClose: () => void;
  /** The saved station (created or updated). */
  onSaved: (station: StationDetail) => void;
}

const MAX: Record<StationField, number> = {
  nameTh: STATION_NAME_MAX,
  nameEn: STATION_NAME_MAX,
  province: 0,
  address: STATION_ADDRESS_MAX,
};

/** Create or edit a station: Thai name, English name (optional), province, address. */
export function StationFormDialog({ station, onClose, onSaved }: StationFormDialogProps) {
  const t = useTranslations("stations.form");
  const tRoot = useTranslations();
  const titleId = useId();
  const nameRef = useRef<HTMLInputElement>(null);
  const create = useCreateStation();
  const update = useUpdateStation(station?.id ?? "");
  const [rootCode, setRootCode] = useState<string | null>(null);
  const busy = create.isPending || update.isPending;
  // Also given to the inputs as `defaultValue`: register() fills them through
  // refs, which the first (server) render does not have.
  const [defaults] = useState(() => stationFormDefaults(station));
  const locale = useLocale() as Locale;
  const options = useMemo(
    () => provinceOptions(station?.province, locale),
    [station?.province, locale],
  );
  const {
    register,
    control,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<StationFormValues>({
    resolver: zodResolver(stationFormSchema(station?.province)),
    defaultValues: defaults,
  });
  const { ref: nameFormRef, ...nameProps } = register("nameTh");
  const addressError = errors.address?.message;

  const fieldText = (field: StationField, code: string | undefined): string | undefined =>
    code ? tRoot(fieldErrorMessageKey(code), { max: MAX[field] }) : undefined;

  const submit = handleSubmit(async (values) => {
    if (busy) return;
    setRootCode(null);
    try {
      if (station) {
        const body = stationUpdateBody(station, values);
        onSaved(Object.keys(body).length === 0 ? station : await update.mutateAsync(body));
      } else {
        onSaved(
          await create.mutateAsync({
            nameTh: values.nameTh,
            ...(values.nameEn ? { nameEn: values.nameEn } : {}),
            province: values.province,
            address: values.address,
          }),
        );
      }
    } catch (raw) {
      const result = stationSubmitErrors(parseApiError(raw));
      for (const field of STATION_FIELDS) {
        const code = result.fields[field];
        if (code) setError(field, { type: "server", message: code });
      }
      setRootCode(result.rootCode);
    }
  });

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={nameRef}
      labelledBy={titleId}
      testId="station-form-dialog"
      className="lg:w-130"
    >
      <h2 id={titleId} className="text-xl font-bold">
        {station ? t("editTitle") : t("createTitle")}
      </h2>
      <form noValidate onSubmit={(event) => void submit(event)} className="flex flex-col gap-3.5">
        <TextField
          {...nameProps}
          ref={(el) => {
            nameFormRef(el);
            nameRef.current = el;
          }}
          defaultValue={defaults.nameTh}
          id="station-name-th"
          field="nameTh"
          label={t("nameTh")}
          hint={t("nameHint")}
          autoComplete="off"
          disabled={busy}
          error={fieldText("nameTh", errors.nameTh?.message)}
        />
        <TextField
          {...register("nameEn")}
          defaultValue={defaults.nameEn}
          id="station-name-en"
          field="nameEn"
          label={
            <>
              {t("nameEn")} <span className="font-normal text-muted">{t("optional")}</span>
            </>
          }
          autoComplete="off"
          lang="en"
          disabled={busy}
          error={fieldText("nameEn", errors.nameEn?.message)}
        />
        <Controller
          control={control}
          name="province"
          render={({ field }) => (
            <ProvinceCombobox
              id="station-province"
              label={t("province")}
              value={field.value}
              options={options}
              disabled={busy}
              onChange={field.onChange}
              error={fieldText("province", errors.province?.message)}
            />
          )}
        />
        <div className="flex flex-col gap-1.5">
          <label htmlFor="station-address" className="text-sm font-medium">
            {t("address")}
          </label>
          <textarea
            {...register("address")}
            defaultValue={defaults.address}
            id="station-address"
            data-testid="station-address"
            rows={3}
            disabled={busy}
            aria-invalid={addressError ? true : undefined}
            aria-describedby={addressError ? "station-address-error" : undefined}
            className={cn(
              "min-h-24 rounded-field border border-line-strong bg-surface px-3.5 py-2.5 text-base leading-normal text-ink focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand",
              addressError && "border-danger-strong",
            )}
          />
          {addressError ? (
            <p
              id="station-address-error"
              data-testid="field-error-address"
              className="text-caption text-danger"
            >
              {fieldText("address", addressError)}
            </p>
          ) : null}
        </div>
        {rootCode ? (
          <Alert tone="error" data-testid="station-form-error">
            {tRoot(errorMessageKey(rootCode))}
          </Alert>
        ) : null}
        <div className={DIALOG_ACTIONS}>
          <Button
            type="submit"
            size="lg"
            data-testid="station-form-submit"
            disabled={busy}
            aria-busy={busy}
            className="lg:whitespace-nowrap"
          >
            {busy ? <Spinner /> : null}
            {station ? t("save") : t("submitCreate")}
          </Button>
          <Button
            intent="outline"
            size="lg"
            data-testid="station-form-cancel"
            disabled={busy}
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
        </div>
      </form>
    </ModalDialog>
  );
}
