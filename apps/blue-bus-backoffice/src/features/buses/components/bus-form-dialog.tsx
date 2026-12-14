"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslations } from "next-intl";
import { useId, useMemo, useRef, useState } from "react";
import { Controller, useForm, useWatch } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { Dropdown } from "@/components/dropdown";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { TextField } from "@/components/text-field";
import { errorMessageKey, fieldErrorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import { useCreateBus, useUpdateBus } from "../api/use-buses";
import type { BusDetail, BusLayout, BusPatch, BusType } from "../types";
import {
  BUS_FIELDS,
  busFormErrorFromApi,
  busFormSchema,
  PLATE_MAX,
  type BusField,
  type BusFormOutput,
  type BusFormValues,
} from "../utils/bus-form";
import { MAX_ROWS, MIN_ROWS, seatLayout } from "../utils/seat-layout";
import { SeatPreview } from "./seat-preview";
import { Spinner } from "./spinner";

export interface BusFormDialogProps {
  /** `create` asks for everything; `edit` changes the plate and the type only. */
  mode: "create" | "edit";
  /** The bus being edited (edit mode). */
  bus?: BusDetail;
  /** Create mode: overrides the defaults (a standard 2-2 bus of 10 rows). */
  initialValues?: Partial<BusFormValues>;
  onClose: () => void;
  /** The saved bus (created or updated). */
  onSaved: (bus: BusDetail) => void;
}

const TYPES: readonly BusType[] = ["standard", "vip"];
const LAYOUTS: readonly BusLayout[] = ["2-2", "2-1"];
const CREATE_DEFAULTS: BusFormValues = { plate: "", type: "standard", layout: "2-2", rowCount: 10 };

function defaultsFor(
  mode: "create" | "edit",
  bus: BusDetail | undefined,
  initial: Partial<BusFormValues> = {},
): BusFormValues {
  if (mode === "edit" && bus) {
    return { plate: bus.plate, type: bus.type, layout: bus.layout, rowCount: bus.rowCount };
  }
  return { ...CREATE_DEFAULTS, ...initial };
}

/** Only what changed: an unchanged form saves nothing. */
function editPatch(bus: BusDetail, values: BusFormOutput): BusPatch {
  const patch: BusPatch = {};
  if (values.plate !== bus.plate) patch.plate = values.plate;
  if (values.type !== bus.type) patch.type = values.type;
  return patch;
}

/** The draft layout and its seat count, updated as the form changes. */
function LayoutPreview({ layout, rowCount }: { layout: BusLayout; rowCount: number }) {
  const t = useTranslations("buses.form");
  const seats = seatLayout(layout, rowCount);
  return (
    <div
      data-testid="bus-form-preview"
      className="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-surface-muted p-3 lg:w-55 lg:flex-none lg:flex-col lg:flex-nowrap lg:items-stretch lg:justify-start lg:gap-2.5 lg:self-start lg:p-3.5"
    >
      <span className="text-sm font-semibold">{t("previewTitle")}</span>
      <p
        data-testid="bus-form-capacity"
        aria-live="polite"
        className="order-2 text-sm lg:order-3 lg:text-center"
      >
        {t("total")} <b className="text-lg font-bold tabular-nums">{seats.length}</b>{" "}
        {t("seatsUnit")}
      </p>
      <div className="order-3 flex basis-full justify-center lg:order-2 lg:basis-auto">
        <SeatPreview seats={seats} layout={layout} size="sm" />
      </div>
    </div>
  );
}

/** "เพิ่มรถ" (plate, type, layout, rows, with a live seat preview) or "แก้ไขข้อมูล" (plate, type). */
export function BusFormDialog({ mode, bus, initialValues, onClose, onSaved }: BusFormDialogProps) {
  const t = useTranslations("buses.form");
  const tType = useTranslations("buses.type");
  const tRoot = useTranslations();
  const titleId = useId();
  const layoutName = useId();
  const plateRef = useRef<HTMLInputElement>(null);
  const create = useCreateBus();
  const update = useUpdateBus(bus?.id ?? "");
  const [rootCode, setRootCode] = useState<string | null>(null);
  const busy = create.isPending || update.isPending;
  const editing = mode === "edit";
  // Also given to the plate input as `defaultValue`: register() fills it through
  // a ref, which the first (server) render does not have.
  const [defaults] = useState(() => defaultsFor(mode, bus, initialValues));
  const {
    register,
    control,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<BusFormValues, unknown, BusFormOutput>({
    resolver: zodResolver(busFormSchema),
    defaultValues: defaults,
  });
  const [layout, rowCount] = useWatch({ control, name: ["layout", "rowCount"] });
  const { ref: plateFormRef, ...plateProps } = register("plate");
  const typeOptions = useMemo(
    () => TYPES.map((value) => ({ value, label: tType(value) })),
    [tType],
  );
  const rowOptions = useMemo(
    () =>
      Array.from({ length: MAX_ROWS - MIN_ROWS + 1 }, (_, i) => {
        const count = MIN_ROWS + i;
        return { value: String(count), label: t("rowCountValue", { count }) };
      }),
    [t],
  );

  const fieldText = (code: string | undefined): string | undefined =>
    code ? tRoot(fieldErrorMessageKey(code), { max: PLATE_MAX }) : undefined;

  const submit = handleSubmit(async (values) => {
    if (busy) return;
    setRootCode(null);
    try {
      if (editing && bus) {
        const patch = editPatch(bus, values);
        onSaved(Object.keys(patch).length === 0 ? bus : await update.mutateAsync(patch));
      } else {
        onSaved(await create.mutateAsync(values));
      }
    } catch (raw) {
      const result = busFormErrorFromApi(parseApiError(raw));
      for (const field of BUS_FIELDS) {
        const code = result.fields[field];
        if (code) setError(field, { type: "server", message: code });
      }
      setRootCode(result.rootCode);
    }
  });

  const fieldError = (field: BusField) => fieldText(errors[field]?.message);

  const fields = (
    <div className="flex min-w-0 flex-1 flex-col gap-3.5">
      <TextField
        {...plateProps}
        ref={(el) => {
          plateFormRef(el);
          plateRef.current = el;
        }}
        defaultValue={defaults.plate}
        id="bus-form-plate"
        field="plate"
        label={t("plate")}
        placeholder={t("platePlaceholder")}
        autoComplete="off"
        disabled={busy}
        error={fieldError("plate")}
      />
      <div className="flex flex-col gap-1.5">
        <label htmlFor="bus-form-type" className="text-sm font-medium">
          {t("type")}
        </label>
        <Controller
          control={control}
          name="type"
          render={({ field }) => (
            <Dropdown
              id="bus-form-type"
              data-testid="bus-form-type"
              value={field.value}
              options={typeOptions}
              disabled={busy}
              onChange={field.onChange}
              onBlur={field.onBlur}
              className="h-11"
            />
          )}
        />
      </div>
      {editing ? null : (
        <>
          <fieldset disabled={busy} className="flex min-w-0 flex-col gap-1.5">
            <legend className="float-left mb-1.5 w-full text-sm font-medium">{t("layout")}</legend>
            <Controller
              control={control}
              name="layout"
              render={({ field }) => (
                <div className="clear-left flex gap-2">
                  {LAYOUTS.map((value) => (
                    <label
                      key={value}
                      className="flex flex-1 cursor-pointer flex-col gap-0.5 rounded-field border border-line-strong bg-surface px-3 py-2.5 has-checked:border-2 has-checked:border-brand has-checked:bg-brand-subtle has-checked:px-2.75 has-checked:py-2.25 has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-brand"
                    >
                      <input
                        type="radio"
                        name={layoutName}
                        value={value}
                        checked={field.value === value}
                        data-testid={`bus-form-layout-${value}`}
                        onChange={() => {
                          field.onChange(value);
                        }}
                        className="sr-only"
                      />
                      <span className="text-lead font-semibold tabular-nums">{value}</span>
                      <span className="text-caption text-muted">{t(`layoutHint.${value}`)}</span>
                    </label>
                  ))}
                </div>
              )}
            />
          </fieldset>
          <div className="flex flex-col gap-1.5">
            <label htmlFor="bus-form-row-count" className="text-sm font-medium">
              {t("rowCount")}
            </label>
            <Controller
              control={control}
              name="rowCount"
              render={({ field }) => (
                <Dropdown
                  id="bus-form-row-count"
                  data-testid="bus-form-row-count"
                  value={String(field.value)}
                  options={rowOptions}
                  disabled={busy}
                  onChange={(value) => {
                    field.onChange(Number(value));
                  }}
                  onBlur={field.onBlur}
                  aria-invalid={errors.rowCount ? true : undefined}
                  className="h-11"
                />
              )}
            />
            {errors.rowCount ? (
              <p data-testid="field-error-rowCount" className="text-caption text-danger">
                {fieldError("rowCount")}
              </p>
            ) : (
              <p className="text-caption text-muted max-lg:hidden">{t("rowCountHint")}</p>
            )}
          </div>
          <p className="text-caption leading-normal text-muted max-lg:hidden">
            {t("layoutLockedHint")}
          </p>
        </>
      )}
    </div>
  );

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={plateRef}
      labelledBy={titleId}
      testId="bus-form-dialog"
      className={editing ? "lg:w-130" : "lg:w-180"}
    >
      <h2 id={titleId} className="text-xl font-bold">
        {editing ? t("editTitle") : t("createTitle")}
      </h2>
      <form noValidate onSubmit={(event) => void submit(event)} className="flex flex-col gap-3.5">
        {editing ? (
          fields
        ) : (
          <div className="flex flex-col gap-3.5 lg:flex-row lg:gap-6">
            {fields}
            <LayoutPreview layout={layout} rowCount={rowCount} />
          </div>
        )}
        {rootCode ? (
          <Alert tone="error" data-testid="bus-form-error">
            {tRoot(errorMessageKey(rootCode))}
          </Alert>
        ) : null}
        <div className={DIALOG_ACTIONS}>
          <Button
            type="submit"
            size="lg"
            data-testid="bus-form-submit"
            disabled={busy}
            aria-busy={busy}
            className="lg:whitespace-nowrap"
          >
            {busy ? <Spinner /> : null}
            {editing ? t("save") : t("submitCreate")}
          </Button>
          <Button
            intent="outline"
            size="lg"
            data-testid="bus-form-cancel"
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
