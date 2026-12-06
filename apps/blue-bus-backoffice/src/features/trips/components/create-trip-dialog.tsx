"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useLocale, useTranslations } from "next-intl";
import { useId, useMemo, useRef, useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { TextField } from "@/components/text-field";
import { errorMessageKey, fieldErrorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import { formatDepartureTime, formatTime, formatTripDate, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { useCreateTrip } from "../api/use-trips";
import type { AdminBus, AdminRoute, AdminTrip, TripProbe } from "../types";
import {
  tripFieldOf,
  tripFormDefaults,
  tripFormSchema,
  tripInstants,
  toCreateTripInput,
  type TripFormField,
  type TripFormInput,
  type TripFormOutput,
} from "../utils/trip-form";
import { BusPicker } from "./bus-picker";
import { CloseIcon } from "./icons";
import { Spinner } from "./spinner";

/** Top-level API codes shown under the field they are about. */
const CODE_FIELD: Record<string, TripFormField> = {
  TRIP_BUS_OVERLAP: "busId",
  BUS_INACTIVE: "busId",
  BUS_NOT_FOUND: "busId",
  ROUTE_INACTIVE: "routeId",
  ROUTE_NOT_FOUND: "routeId",
};
/** Codes that mean a list under a field was stale; it has refetched. */
const STALE_BUS = new Set(["TRIP_BUS_OVERLAP", "BUS_INACTIVE", "BUS_NOT_FOUND"]);
const STALE_ROUTE = new Set(["ROUTE_INACTIVE", "ROUTE_NOT_FOUND"]);

export interface CreateTripDialogProps {
  /** Routes that can take a trip (active, with both stations active). */
  routes: AdminRoute[];
  /** YYYY-MM-DD in Asia/Bangkok; earlier days are refused. */
  today: string;
  /** The list's day, when it is today or later; the date starts there. */
  defaultDate: string;
  defaultRouteId?: string;
  onClose: () => void;
  onCreated: (trip: AdminTrip) => void;
}

/** T6: route, departure day and times (with "+1 วัน"), bus (trip-mode picker) and price. */
export function CreateTripDialog({
  routes,
  today,
  defaultDate,
  defaultRouteId,
  onClose,
  onCreated,
}: CreateTripDialogProps) {
  const t = useTranslations("trips.list.dialog");
  const tRoot = useTranslations();
  const locale = useLocale() as Locale;
  const titleId = useId();
  const busLabelId = useId();
  const busErrorId = useId();
  const priceId = useId();
  const priceErrorId = useId();
  const routeId = useId();
  const routeErrorId = useId();
  const firstRef = useRef<HTMLSelectElement | null>(null);
  const create = useCreateTrip();
  const [selected, setSelected] = useState<AdminBus | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const busy = create.isPending;
  const schema = useMemo(() => tripFormSchema(today), [today]);

  const {
    register,
    handleSubmit,
    setValue,
    setError,
    clearErrors,
    control,
    formState: { errors, isSubmitted },
  } = useForm<TripFormInput, unknown, TripFormOutput>({
    resolver: zodResolver(schema),
    defaultValues: {
      ...tripFormDefaults(today),
      date: defaultDate,
      routeId: routes.some((r) => r.id === defaultRouteId) ? (defaultRouteId ?? "") : "",
    },
  });
  const [date, departureTime, arrivalTime] = useWatch({
    control,
    name: ["date", "departureTime", "arrivalTime"],
  });
  const instants = tripInstants(date, departureTime, arrivalTime);
  const probe: TripProbe | undefined = instants
    ? { departureAt: instants.departureAt, arrivalAt: instants.arrivalAt }
    : undefined;
  const when = instants
    ? `${formatDepartureTime(instants.departureAt, locale)}–${formatTime(instants.arrivalAt)}`
    : undefined;

  const fieldText = (field: TripFormField, code: string | undefined): string | undefined => {
    if (!code) return undefined;
    if (code === "REQUIRED") {
      if (field === "routeId") return t("routeRequired");
      if (field === "busId") return t("busRequired");
    }
    if (code === "SAME_TIME") return t("sameTime");
    if (code === "INVALID_PRICE" || (field === "price" && code === "INVALID_VALUE")) {
      return t("invalidPrice");
    }
    if (STALE_BUS.has(code) || STALE_ROUTE.has(code)) return tRoot(errorMessageKey(code));
    return tRoot(fieldErrorMessageKey(code));
  };

  const submit = handleSubmit(async (values) => {
    if (busy) return;
    setFormError(null);
    try {
      const trip = await create.mutateAsync(toCreateTripInput(values));
      onCreated(trip);
    } catch (raw) {
      const error = parseApiError(raw);
      let placed = false;
      for (const f of error.fields) {
        const field = tripFieldOf(f.field);
        if (!field) continue;
        setError(field, { type: "server", message: f.code });
        placed = true;
      }
      const target = CODE_FIELD[error.code];
      if (!placed && target) {
        setError(target, { type: "server", message: error.code });
        placed = true;
      }
      if (!placed) setFormError(tRoot(errorMessageKey(error.code)));
    }
  });

  const busCode = errors.busId?.message;
  const busError = fieldText("busId", busCode);
  const routeCode = errors.routeId?.message;
  const routeError = fieldText("routeId", routeCode);
  const priceError = fieldText("price", errors.price?.message);
  const dateError = fieldText("date", errors.date?.message);
  const route = register("routeId");
  const field =
    "min-h-field rounded-field border border-line-strong bg-surface px-3.5 text-base text-ink focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-brand";

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={firstRef}
      labelledBy={titleId}
      testId="create-trip-dialog"
      className="max-lg:h-[calc(100dvh-1rem)] max-lg:max-h-[calc(100dvh-1rem)] lg:w-150"
    >
      <div className="flex items-center gap-2">
        <h2 id={titleId} className="text-lg font-bold">
          {t("title")}
        </h2>
        <button
          type="button"
          aria-label={t("close")}
          disabled={busy}
          onClick={onClose}
          className="ml-auto inline-flex size-10 items-center justify-center rounded-lg text-muted hover:bg-page focus-visible:outline-2 focus-visible:outline-brand max-lg:size-11"
        >
          <CloseIcon />
        </button>
      </div>
      <p className="-mt-1 text-caption text-muted">{t("hint")}</p>
      <form
        noValidate
        onSubmit={(e) => void submit(e)}
        className="flex flex-col gap-3.5"
        data-testid="create-trip-form"
      >
        <fieldset disabled={busy} className="flex min-w-0 flex-col gap-3.5">
          <div className="flex flex-col gap-1.5">
            <label htmlFor={routeId} className="text-sm font-semibold">
              {t("route")}
            </label>
            <select
              id={routeId}
              data-testid="trip-route"
              aria-invalid={routeError ? true : undefined}
              aria-describedby={routeError ? routeErrorId : undefined}
              className={cn(field, routeError && "border-danger-strong")}
              {...route}
              onChange={(e) => {
                clearErrors("routeId");
                void route.onChange(e);
              }}
              ref={(el) => {
                route.ref(el);
                firstRef.current = el;
              }}
            >
              <option value="">{t("chooseRoute")}</option>
              {routes.map((r) => (
                <option key={r.id} value={r.id}>
                  {routeLabel(r.origin, r.destination, locale)}
                </option>
              ))}
            </select>
            {routes.length === 0 ? (
              <p className="text-caption text-muted">{t("noRoutes")}</p>
            ) : null}
            {routeError ? (
              <div id={routeErrorId} className="flex flex-col gap-0.5">
                <p
                  role="alert"
                  data-testid="field-error-routeId"
                  className="text-caption text-danger"
                >
                  {routeError}
                </p>
                {routeCode && STALE_ROUTE.has(routeCode) ? (
                  <p className="text-caption text-muted">{t("routeRefreshed")}</p>
                ) : null}
              </div>
            ) : null}
          </div>
          <div className="flex flex-wrap items-start gap-3 max-sm:flex-col">
            <div className="min-w-0 flex-[1.3] max-sm:w-full">
              <TextField
                id="trip-date"
                field="date"
                type="date"
                label={t("date")}
                min={today}
                error={dateError}
                hint={t("dateHint")}
                className="tabular-nums"
                {...register("date")}
              />
            </div>
            <div className="min-w-0 flex-1 max-sm:w-full">
              <TextField
                id="trip-departure"
                field="departureTime"
                type="time"
                label={t("departure")}
                error={fieldText("departureTime", errors.departureTime?.message)}
                className="tabular-nums"
                {...register("departureTime")}
              />
            </div>
            <div className="min-w-0 flex-1 max-sm:w-full">
              <TextField
                id="trip-arrival"
                field="arrivalTime"
                type="time"
                label={t("arrival")}
                error={fieldText("arrivalTime", errors.arrivalTime?.message)}
                hint={
                  instants?.nextDay ? (
                    <span
                      data-testid="trip-next-day"
                      className="inline-flex min-h-6 items-center rounded-md bg-warn-subtle px-2 text-xs font-semibold text-warn-foreground"
                    >
                      {t("nextDay", {
                        date: formatTripDate(instants.arrivalAt, locale),
                      })}
                    </span>
                  ) : undefined
                }
                className="tabular-nums"
                {...register("arrivalTime")}
              />
            </div>
          </div>
          <div className="flex flex-col gap-1.5">
            <label id={busLabelId} htmlFor="trip-bus" className="text-sm font-semibold">
              {t("bus")}
            </label>
            <BusPicker
              id="trip-bus"
              labelId={busLabelId}
              probe={probe}
              value={selected}
              availabilityLabel={when}
              invalid={busError !== undefined}
              describedBy={busError !== undefined ? busErrorId : undefined}
              onChange={(bus) => {
                setSelected(bus);
                clearErrors("busId");
                setValue("busId", bus.id, { shouldValidate: isSubmitted, shouldDirty: true });
              }}
            />
            {busError !== undefined ? (
              <div id={busErrorId} className="flex flex-col gap-0.5">
                <p
                  role="alert"
                  data-testid="field-error-busId"
                  className="text-caption leading-normal text-danger"
                >
                  {busError}
                </p>
                {busCode && STALE_BUS.has(busCode) ? (
                  <p className="text-caption text-muted">{t("busRefreshed")}</p>
                ) : null}
              </div>
            ) : null}
          </div>
          <div className="flex flex-col gap-1.5 sm:w-1/2">
            <label htmlFor={priceId} className="text-sm font-medium">
              {t("price")}
            </label>
            <div
              className={cn(
                "flex h-field items-center gap-2 rounded-field border border-line-strong bg-surface px-3.5 focus-within:border-brand focus-within:outline-2 focus-within:outline-brand",
                priceError && "border-danger-strong",
              )}
            >
              <span aria-hidden="true" className="text-muted">
                ฿
              </span>
              <input
                id={priceId}
                inputMode="decimal"
                autoComplete="off"
                data-testid="trip-price"
                aria-invalid={priceError ? true : undefined}
                aria-describedby={priceError ? priceErrorId : undefined}
                className="min-w-0 flex-1 bg-transparent text-base tabular-nums outline-none"
                {...register("price")}
              />
            </div>
            {priceError ? (
              <p
                id={priceErrorId}
                data-testid="field-error-price"
                className="text-caption text-danger"
              >
                {priceError}
              </p>
            ) : null}
          </div>
        </fieldset>
        {formError ? (
          <Alert tone="error" data-testid="trip-create-error">
            {formError}
          </Alert>
        ) : null}
        <div className={cn(DIALOG_ACTIONS, "max-lg:flex-row-reverse max-lg:*:flex-1")}>
          <Button
            type="submit"
            size="lg"
            data-testid="trip-create"
            disabled={busy}
            aria-busy={busy}
          >
            {busy ? <Spinner /> : null}
            {t("submit")}
          </Button>
          <Button intent="outline" size="lg" disabled={busy} onClick={onClose}>
            {t("cancel")}
          </Button>
        </div>
      </form>
    </ModalDialog>
  );
}
