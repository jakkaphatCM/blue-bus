"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useLocale, useTranslations } from "next-intl";
import { useId, useMemo, useRef, useState, type ReactNode } from "react";
import { Controller, useForm, useWatch } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { CalendarIcon, DatePicker } from "@/components/date-picker";
import { Dropdown } from "@/components/dropdown";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { TextField } from "@/components/text-field";
import { errorMessageKey, fieldErrorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import { formatCurrency } from "@/lib/format-currency";
import { formatDepartureTime, formatTime, formatTripDate, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { useBuses } from "../api/use-buses";
import { useAdminRoutes } from "../api/use-schedules";
import { useEditTrip } from "../api/use-trip-ops";
import type { AdminBus, AdminRoute, LockedField, TripOpsView, TripProbe } from "../types";
import {
  editFieldOf,
  editFormDefaults,
  timeChangeWarning,
  toEditTripInput,
  tripFormSchema,
  tripInstants,
  type TripFormField,
  type TripFormInput,
  type TripFormOutput,
} from "../utils/trip-form";
import { routeOptions, todayInBangkok } from "../utils/trip-list";
import { holdDeadlineTime, lockedReason } from "../utils/trip-ops";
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

/** A server field error with its params (BEFORE_HOLD_DEADLINE carries the deadline). */
type ServerError = Record<string, unknown> | undefined;

const DIALOG_CLASS = "max-lg:h-[calc(100dvh-1rem)] max-lg:max-h-[calc(100dvh-1rem)] lg:w-150";

function DialogHeader({ titleId, title, busy, onClose }: HeaderProps) {
  const t = useTranslations("trips.page.edit");
  return (
    <div className="flex items-center gap-2">
      <h2 id={titleId} className="text-lg font-bold">
        {title}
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
  );
}

interface HeaderProps {
  titleId: string;
  title: string;
  busy: boolean;
  onClose: () => void;
}

/** A field the server will not let change: read-only, with a lock and why (the P4 "field locked"). */
function LockedBox({
  id,
  label,
  reason,
  testId,
  children,
}: {
  id: string;
  label: string;
  reason: string;
  testId: string;
  children: ReactNode;
}) {
  return (
    <div className="flex min-w-0 flex-col gap-1.5">
      <span id={`${id}-label`} className="text-sm font-semibold">
        {label}
      </span>
      <div
        role="textbox"
        aria-readonly="true"
        aria-labelledby={`${id}-label`}
        aria-describedby={`${id}-why`}
        data-testid={testId}
        className="flex min-h-field items-center gap-2 rounded-field border border-line bg-page px-3.5 py-2 text-base text-muted"
      >
        <span className="min-w-0 flex-1">{children}</span>
        <span aria-hidden="true">🔒</span>
      </div>
      <p id={`${id}-why`} className="text-caption text-muted">
        {reason}
      </p>
    </div>
  );
}

export interface EditTripDialogProps {
  trip: TripOpsView;
  onClose: () => void;
}

/**
 * P4: edit a scheduled trip. The server's `locks` decide which fields are
 * read-only (live business locks route, bus and price and keeps the date to the
 * same service day; history alone locks the bus); the API re-checks them under
 * lock. Routes and buses load first, because the trip names its bus only by plate.
 */
export function EditTripDialog({ trip, onClose }: EditTripDialogProps) {
  const t = useTranslations("trips.page.edit");
  const routes = useAdminRoutes();
  const buses = useBuses();
  const titleId = useId();
  const closeRef = useRef<HTMLButtonElement | null>(null);
  if (routes.data && buses.data) {
    return <EditTripForm trip={trip} routes={routes.data} buses={buses.data} onClose={onClose} />;
  }
  const failed = routes.isError || buses.isError;
  return (
    <ModalDialog
      busy={false}
      onClose={onClose}
      initialFocusRef={closeRef}
      labelledBy={titleId}
      testId="edit-trip-dialog"
      className={DIALOG_CLASS}
    >
      <div className="flex items-center gap-2">
        <h2 id={titleId} className="text-lg font-bold">
          {failed ? t("loadError") : t("loading")}
        </h2>
        <button
          ref={closeRef}
          type="button"
          aria-label={t("close")}
          onClick={onClose}
          className="ml-auto inline-flex size-10 items-center justify-center rounded-lg text-muted hover:bg-page focus-visible:outline-2 focus-visible:outline-brand max-lg:size-11"
        >
          <CloseIcon />
        </button>
      </div>
      {failed ? null : (
        <div className="flex justify-center py-6">
          <Spinner />
        </div>
      )}
    </ModalDialog>
  );
}

function EditTripForm({
  trip,
  routes,
  buses,
  onClose,
}: EditTripDialogProps & { routes: AdminRoute[]; buses: AdminBus[] }) {
  const t = useTranslations("trips.page.edit");
  const tCreate = useTranslations("trips.list.dialog");
  const tDate = useTranslations("trips.list.date");
  const tRoot = useTranslations();
  const locale = useLocale() as Locale;
  const titleId = useId();
  const routeId = useId();
  const routeErrorId = useId();
  const busLabelId = useId();
  const busErrorId = useId();
  const priceId = useId();
  const priceErrorId = useId();
  const dateId = useId();
  const dateLabelId = useId();
  const dateErrorId = useId();
  const lockIds = { route: useId(), bus: useId(), price: useId() };
  const firstRef = useRef<HTMLButtonElement | null>(null);
  const edit = useEditTrip(trip.id);
  const initialBus = buses.find((b) => b.plate === trip.busPlate) ?? null;
  const [selected, setSelected] = useState<AdminBus | null>(initialBus);
  const [formError, setFormError] = useState<string | null>(null);
  const [serverParams, setServerParams] = useState<Partial<Record<TripFormField, ServerError>>>({});
  const busy = edit.isPending;
  const defaults = useMemo(() => editFormDefaults(trip, initialBus?.id ?? ""), [trip, initialBus]);
  const today = todayInBangkok(new Date());
  // A trip already past its day (overdue) must still be editable without moving its day.
  const minDate = defaults.date < today ? defaults.date : today;
  const schema = useMemo(() => tripFormSchema(minDate), [minDate]);

  const reason = (field: LockedField): string | null => {
    const r = lockedReason(field, trip);
    return r === null ? null : t(r === "live" ? "lockedLive" : "lockedHistory");
  };
  const routeLocked = reason("route");
  const busLocked = reason("bus");
  const priceLocked = reason("price");
  const liveCount = trip.seats.sold + trip.seats.pendingPayment;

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
    defaultValues: defaults,
  });
  const [date, departureTime, arrivalTime, busId] = useWatch({
    control,
    name: ["date", "departureTime", "arrivalTime", "busId"],
  });
  const instants = tripInstants(date, departureTime, arrivalTime);
  const probe: TripProbe | undefined = instants
    ? { departureAt: instants.departureAt, arrivalAt: instants.arrivalAt, excludeTripId: trip.id }
    : undefined;
  const when = instants
    ? `${formatDepartureTime(instants.departureAt, locale)}–${formatTime(instants.arrivalAt)}`
    : undefined;
  const emailCount = timeChangeWarning(trip, { date, departureTime, arrivalTime });
  const busChanged = !trip.locks.bus && busId !== "" && busId !== defaults.busId;

  const usableRoutes = routes.filter((r) => r.usable || r.id === trip.routeId);

  const fieldText = (field: TripFormField, code: string | undefined): string | undefined => {
    if (!code) return undefined;
    if (code === "REQUIRED") {
      if (field === "routeId") return tCreate("routeRequired");
      if (field === "busId") return tCreate("busRequired");
    }
    if (code === "SAME_TIME") return tCreate("sameTime");
    if (code === "INVALID_PRICE" || (field === "price" && code === "INVALID_VALUE")) {
      return tCreate("invalidPrice");
    }
    if (code === "BEFORE_HOLD_DEADLINE") {
      const deadline = serverParams[field]?.deadline;
      return tRoot(fieldErrorMessageKey(code), {
        time: typeof deadline === "string" ? holdDeadlineTime(deadline) : "",
      });
    }
    if (code in CODE_FIELD || code.endsWith("_INACTIVE")) return tRoot(errorMessageKey(code));
    return tRoot(fieldErrorMessageKey(code));
  };

  const submit = handleSubmit(async (values) => {
    if (busy) return;
    setFormError(null);
    setServerParams({});
    if (trip.locks.dateMove && values.date !== defaults.date) {
      setError("date", { type: "server", message: "DATE_MOVE_LOCKED" });
      return;
    }
    try {
      await edit.mutateAsync(toEditTripInput(values));
      onClose();
    } catch (raw) {
      const error = parseApiError(raw);
      const params: Partial<Record<TripFormField, ServerError>> = {};
      let placed = false;
      for (const f of error.fields) {
        const field = editFieldOf(f.field, f.code);
        if (!field) continue;
        setError(field, { type: "server", message: f.code });
        params[field] = f.params;
        placed = true;
      }
      setServerParams(params);
      const target = CODE_FIELD[error.code];
      if (!placed && target) {
        setError(target, { type: "server", message: error.code });
        placed = true;
      }
      if (!placed) setFormError(tRoot(errorMessageKey(error.code)));
    }
  });

  const routeError = fieldText("routeId", errors.routeId?.message);
  const busError = fieldText("busId", errors.busId?.message);
  const priceError = fieldText("price", errors.price?.message);
  const dateError = fieldText("date", errors.date?.message);
  const hint = trip.locks.route
    ? null
    : trip.locks.bus
      ? t("hintHistory")
      : trip.scheduleId !== null
        ? t("hintSlot")
        : t("hintFree");

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={firstRef}
      labelledBy={titleId}
      testId="edit-trip-dialog"
      className={DIALOG_CLASS}
    >
      <DialogHeader
        titleId={titleId}
        title={t("title", {
          time: formatTime(trip.departureAt),
          route: routeLabel(trip.origin, trip.destination, locale),
        })}
        busy={busy}
        onClose={onClose}
      />
      {hint ? <p className="-mt-1 text-caption text-muted">{hint}</p> : null}
      <form
        noValidate
        onSubmit={(e) => void submit(e)}
        className="flex flex-col gap-3.5"
        data-testid="edit-trip-form"
      >
        <fieldset disabled={busy} className="flex min-w-0 flex-col gap-3.5">
          {routeLocked ? (
            <LockedBox
              id={lockIds.route}
              label={t("route")}
              reason={routeLocked}
              testId="edit-locked-route"
            >
              {routeLabel(trip.origin, trip.destination, locale)}
            </LockedBox>
          ) : (
            <div className="flex flex-col gap-1.5">
              <label htmlFor={routeId} className="text-sm font-semibold">
                {t("route")}
              </label>
              <Controller
                control={control}
                name="routeId"
                render={({ field }) => (
                  <Dropdown
                    id={routeId}
                    data-testid="edit-route"
                    aria-invalid={routeError ? true : undefined}
                    aria-describedby={routeError ? routeErrorId : undefined}
                    placeholder={tCreate("chooseRoute")}
                    value={field.value}
                    options={routeOptions(usableRoutes, locale, (route) =>
                      t("inactiveRoute", { route }),
                    )}
                    onChange={(v) => {
                      clearErrors("routeId");
                      field.onChange(v);
                    }}
                    onBlur={field.onBlur}
                    ref={(el) => {
                      field.ref(el);
                      firstRef.current = el;
                    }}
                  />
                )}
              />
              {routeError ? (
                <p
                  id={routeErrorId}
                  role="alert"
                  data-testid="field-error-routeId"
                  className="text-caption text-danger"
                >
                  {routeError}
                </p>
              ) : null}
            </div>
          )}
          <div className="flex flex-wrap items-start gap-3 max-sm:flex-col">
            <div className="flex min-w-0 flex-[1.3] flex-col gap-1.5 max-sm:w-full">
              <label id={dateLabelId} htmlFor={dateId} className="text-sm font-semibold">
                {t("date")}
              </label>
              <DatePicker
                id={dateId}
                data-testid="edit-date"
                value={date}
                min={minDate}
                today={today}
                locale={locale}
                onChange={(day) => {
                  clearErrors("date");
                  setValue("date", day, { shouldDirty: true, shouldValidate: isSubmitted });
                }}
                labels={{
                  dialog: tDate("pick"),
                  prevMonth: tDate("prevMonth"),
                  nextMonth: tDate("nextMonth"),
                  today: tDate("today"),
                }}
                triggerClassName={cn(
                  "flex h-field w-full items-center gap-2.5 rounded-field border border-line-strong bg-surface px-3.5 text-left text-base text-ink tabular-nums hover:border-muted focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand aria-expanded:border-brand max-md:min-h-touch",
                  dateError && "border-danger-strong",
                )}
              >
                <CalendarIcon className="size-4.5" />
                <span className="min-w-0 flex-1 truncate">
                  {formatTripDate(`${date}T12:00:00+07:00`, locale)}
                </span>
              </DatePicker>
              {dateError ? (
                <p
                  id={dateErrorId}
                  role="alert"
                  data-testid="field-error-date"
                  className="text-caption text-danger"
                >
                  {dateError}
                </p>
              ) : null}
            </div>
            <div className="min-w-0 flex-1 max-sm:w-full">
              <TextField
                id="edit-departure"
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
                id="edit-arrival"
                field="arrivalTime"
                type="time"
                label={t("arrival")}
                error={fieldText("arrivalTime", errors.arrivalTime?.message)}
                hint={
                  instants?.nextDay ? (
                    <span
                      data-testid="edit-next-day"
                      className="inline-flex min-h-6 items-center rounded-md bg-warn-subtle px-2 text-xs font-semibold text-warn-foreground"
                    >
                      {t("nextDay", { date: formatTripDate(instants.arrivalAt, locale) })}
                    </span>
                  ) : undefined
                }
                className="tabular-nums"
                {...register("arrivalTime")}
              />
            </div>
          </div>
          <div className="grid gap-3 sm:grid-cols-2">
            {busLocked ? (
              <LockedBox
                id={lockIds.bus}
                label={t("bus")}
                reason={busLocked}
                testId="edit-locked-bus"
              >
                {trip.busPlate}
              </LockedBox>
            ) : (
              <div className="flex min-w-0 flex-col gap-1.5">
                <label id={busLabelId} htmlFor="edit-bus" className="text-sm font-semibold">
                  {t("bus")}
                </label>
                <BusPicker
                  id="edit-bus"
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
                  <p
                    id={busErrorId}
                    role="alert"
                    data-testid="field-error-busId"
                    className="text-caption leading-normal text-danger"
                  >
                    {busError}
                  </p>
                ) : null}
              </div>
            )}
            {priceLocked ? (
              <LockedBox
                id={lockIds.price}
                label={t("price")}
                reason={priceLocked}
                testId="edit-locked-price"
              >
                <span className="tabular-nums">{formatCurrency(Number(trip.price))}</span>
              </LockedBox>
            ) : (
              <div className="flex min-w-0 flex-col gap-1.5">
                <label htmlFor={priceId} className="text-sm font-semibold">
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
                    data-testid="edit-price"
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
            )}
          </div>
        </fieldset>
        {trip.locks.route && liveCount > 0 ? (
          <Alert tone="info" data-testid="edit-live-note">
            {t("liveNote", { count: liveCount })}
          </Alert>
        ) : null}
        {busChanged ? (
          <Alert tone="info" data-testid="edit-bus-note">
            {t("busChange")}
          </Alert>
        ) : null}
        {emailCount !== null ? (
          <Alert tone="warn" data-testid="edit-time-warning">
            {t("timeChange", {
              from: `${formatTime(trip.departureAt)} – ${formatTime(trip.arrivalAt)}`,
              to: `${departureTime} – ${arrivalTime}`,
              count: emailCount,
            })}
          </Alert>
        ) : null}
        {formError ? (
          <Alert tone="error" data-testid="edit-trip-error">
            {formError}
          </Alert>
        ) : null}
        <div className={cn(DIALOG_ACTIONS, "max-lg:flex-row-reverse max-lg:*:flex-1")}>
          <Button
            type="submit"
            size="lg"
            data-testid="edit-trip-save"
            disabled={busy}
            aria-busy={busy}
          >
            {busy ? <Spinner /> : null}
            {t("save")}
          </Button>
          <Button intent="outline" size="lg" disabled={busy} onClick={onClose}>
            {t("cancel")}
          </Button>
        </div>
      </form>
    </ModalDialog>
  );
}
