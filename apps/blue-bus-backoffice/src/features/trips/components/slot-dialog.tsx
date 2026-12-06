"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { TextField } from "@/components/text-field";
import { errorMessageKey, fieldErrorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import { routeLabel, type StationRef } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { useCreateSchedule, useUpdateSchedule } from "../api/use-schedules";
import { useScheduleText } from "../hooks/use-schedule-text";
import type {
  AdminBus,
  BusRef,
  Schedule,
  ScheduleBusConflictParams,
  SlotProbe,
  SyncReport,
} from "../types";
import { conflictParams } from "../utils/schedule-notes";
import {
  slotFieldOf,
  slotFormDefaults,
  slotFormSchema,
  toScheduleInput,
  type SlotFormField,
  type SlotFormInput,
  type SlotFormOutput,
} from "../utils/slot-form";
import { toDuration, tripsPerWeek } from "../utils/timetable";
import { BusName } from "./bus-name";
import { BusPicker } from "./bus-picker";
import { CloseIcon, InfoIcon } from "./icons";
import { Spinner } from "./spinner";
import { SwitchTrack } from "./toggle-switch";

const WEEK = [1, 2, 3, 4, 5, 6, 7] as const;
/** The generation window, `ScheduleHorizonDays` in the API. */
const HORIZON_DAYS = 14;
/** Bus errors that mean the list under the picker was stale; it has refetched. */
const STALE_BUS_CODES = new Set(["SCHEDULE_BUS_CONFLICT", "BUS_INACTIVE", "BUS_NOT_FOUND"]);

export interface SlotDialogProps {
  /** The slot's route: fixed (a route change is delete and add). */
  route: { id: string; origin: StationRef; destination: StationRef };
  /** The slot to edit; absent to add one. */
  schedule?: Schedule;
  /** Buses that have any slot, so a free bus without one reads "ยังไม่มีรอบ". */
  busesWithSlots?: ReadonlySet<string>;
  onClose: () => void;
  /** Saved: the report goes to the route group. */
  onSaved: (action: "created" | "saved", report: SyncReport, schedule: Schedule) => void;
}

/**
 * T2 (edit), T3 (add), T8 (mobile sheet). Departure and arrival times, with
 * "(+1 วัน)" when arrival ≤ departure (the API gets `durationMinutes`), the
 * weekday toggles with "ทุกวัน" and a live count, the bus picker probed with
 * those values, price and the active switch. API errors land under their
 * field; SCHEDULE_BUS_CONFLICT names the other slot (T3b).
 */
export function SlotDialog({ route, schedule, busesWithSlots, onClose, onSaved }: SlotDialogProps) {
  const t = useTranslations("trips.schedules.dialog");
  const tSlot = useTranslations("trips.schedules.slot");
  const tDays = useTranslations("trips.weekdays");
  const tRoot = useTranslations();
  const text = useScheduleText();
  const titleId = useId();
  const busLabelId = useId();
  const busErrorId = useId();
  const priceId = useId();
  const priceErrorId = useId();
  const daysErrorId = useId();
  const firstRef = useRef<HTMLInputElement | null>(null);
  const create = useCreateSchedule();
  const update = useUpdateSchedule(schedule?.id ?? "");
  const [selected, setSelected] = useState<BusRef | AdminBus | null>(schedule?.bus ?? null);
  const [conflict, setConflict] = useState<ScheduleBusConflictParams | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const busy = create.isPending || update.isPending;

  const {
    register,
    handleSubmit,
    setValue,
    setError,
    clearErrors,
    control,
    formState: { errors, isSubmitted },
  } = useForm<SlotFormInput, unknown, SlotFormOutput>({
    resolver: zodResolver(slotFormSchema),
    defaultValues: slotFormDefaults(schedule),
  });
  const [departureTime, arrivalTime, weekdays, active] = useWatch({
    control,
    name: ["departureTime", "arrivalTime", "weekdays", "active"],
  });
  const run = toDuration(departureTime, arrivalTime);
  const probe: SlotProbe = {
    departureTime,
    durationMinutes: run?.minutes ?? 0,
    weekdays,
    ...(schedule ? { excludeScheduleId: schedule.id } : {}),
  };
  const when = run ? text.when({ departureTime, arrivalTime, weekdays }) : undefined;

  const fieldText = (field: SlotFormField, code: string | undefined): string | undefined => {
    if (!code) return undefined;
    if (code === "REQUIRED") {
      if (field === "weekdays") return t("weekdaysRequired");
      if (field === "busId") return t("busRequired");
    }
    if (code === "SAME_TIME") return t("sameTime");
    if (code === "INVALID_PRICE" || (field === "price" && code === "INVALID_VALUE")) {
      return t("invalidPrice");
    }
    if (STALE_BUS_CODES.has(code)) return tRoot(errorMessageKey(code));
    return tRoot(fieldErrorMessageKey(code));
  };

  const setWeekdays = (next: number[]) => {
    setValue("weekdays", next, { shouldValidate: isSubmitted, shouldDirty: true });
  };
  const toggleDay = (day: number) => {
    setWeekdays(weekdays.includes(day) ? weekdays.filter((d) => d !== day) : [...weekdays, day]);
  };
  const everyDay = weekdays.length === 7;

  const submit = handleSubmit(async (values) => {
    if (busy) return;
    setFormError(null);
    setConflict(null);
    try {
      const res = schedule
        ? await update.mutateAsync(toScheduleInput(values))
        : await create.mutateAsync(toScheduleInput(values, route.id));
      onSaved(schedule ? "saved" : "created", res.sync, res.schedule);
    } catch (raw) {
      const error = parseApiError(raw);
      let placed = false;
      for (const f of error.fields) {
        const field = slotFieldOf(f.field);
        if (!field) continue;
        setError(field, { type: "server", message: f.code });
        placed = true;
        if (f.code === "SCHEDULE_BUS_CONFLICT") setConflict(conflictParams(f));
      }
      if (!placed && STALE_BUS_CODES.has(error.code)) {
        setError("busId", { type: "server", message: error.code });
        placed = true;
      }
      if (!placed) setFormError(text.writeError(error));
    }
  });

  const busCode = errors.busId?.message;
  const busError =
    busCode === "SCHEDULE_BUS_CONFLICT" && conflict && selected
      ? t.rich("conflict", {
          plate: () => <BusName bus={selected} plateOnly />,
          slot: text.full(conflict),
        })
      : fieldText("busId", busCode);
  const priceError = fieldText("price", errors.price?.message);
  const daysError = fieldText("weekdays", errors.weekdays?.message);
  const dep = register("departureTime");

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={firstRef}
      labelledBy={titleId}
      testId="slot-dialog"
      className="max-lg:h-[calc(100dvh-1rem)] max-lg:max-h-[calc(100dvh-1rem)] lg:w-150"
    >
      <div className="flex items-center gap-2">
        <h2 id={titleId} className="text-lg font-bold">
          {schedule ? t("editTitle") : t("addTitle")}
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
      <form
        noValidate
        onSubmit={(e) => void submit(e)}
        className="flex flex-col gap-3.5"
        data-testid="slot-form"
      >
        <fieldset disabled={busy} className="flex min-w-0 flex-col gap-3.5">
          <div className="flex flex-col gap-1.5">
            <p className="text-sm font-semibold">{t("route")}</p>
            <p
              data-testid="slot-route"
              className="flex min-h-11 items-center rounded-field border border-line bg-surface-sunken px-3 py-2 text-[15px] leading-snug text-ink-soft"
            >
              {routeLabel(route.origin, route.destination, text.locale)}
            </p>
          </div>
          <div className="flex items-start gap-3">
            <div className="flex-1">
              <TextField
                id="slot-departure"
                field="departureTime"
                type="time"
                label={t("departure")}
                error={fieldText("departureTime", errors.departureTime?.message)}
                className="tabular-nums"
                {...dep}
                ref={(el) => {
                  dep.ref(el);
                  firstRef.current = el;
                }}
              />
            </div>
            <div className="flex-1">
              <TextField
                id="slot-arrival"
                field="arrivalTime"
                type="time"
                label={t("arrival")}
                error={fieldText("arrivalTime", errors.arrivalTime?.message)}
                hint={
                  run?.nextDay ? (
                    <span
                      data-testid="slot-next-day"
                      className="inline-flex h-6 items-center rounded-md bg-warn-subtle px-2 text-xs font-semibold text-warn-foreground"
                    >
                      <span className="max-lg:hidden">{t("nextDay")}</span>
                      <span className="lg:hidden">{tSlot("nextDay")}</span>
                    </span>
                  ) : undefined
                }
                className="tabular-nums"
                {...register("arrivalTime")}
              />
            </div>
          </div>
          <fieldset
            className="flex min-w-0 flex-col gap-1.5"
            aria-describedby={daysError ? daysErrorId : undefined}
          >
            <legend className="mb-1.5 text-sm font-semibold">{t("weekdays")}</legend>
            <div className="flex flex-wrap items-center gap-1.5">
              {WEEK.map((d) => {
                const on = weekdays.includes(d);
                return (
                  <button
                    key={d}
                    type="button"
                    aria-pressed={on}
                    data-testid={`slot-day-${String(d)}`}
                    onClick={() => {
                      toggleDay(d);
                    }}
                    className={cn(
                      "inline-flex h-11 min-w-11 items-center justify-center rounded-field border px-1.5 text-sm font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand max-lg:w-11 max-lg:px-0",
                      on
                        ? "border-brand bg-brand text-brand-foreground"
                        : "border-divider bg-surface text-ink-soft hover:bg-page",
                    )}
                  >
                    {tDays(`short.${String(d)}`)}
                  </button>
                );
              })}
              <div className="flex items-center gap-1.5 max-lg:w-full lg:contents">
                <button
                  type="button"
                  aria-pressed={everyDay}
                  data-testid="slot-every-day"
                  onClick={() => {
                    setWeekdays(everyDay ? [] : [...WEEK]);
                  }}
                  className="inline-flex h-11 items-center justify-center rounded-field border border-dashed border-brand/50 px-3.5 text-sm font-semibold text-brand hover:bg-brand-subtle focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
                >
                  {t("everyDay")}
                </button>
                <span
                  aria-live="polite"
                  data-testid="slot-per-week"
                  className="ml-auto text-sm font-semibold text-brand-subtle-foreground tabular-nums"
                >
                  {tSlot("perWeek", { count: tripsPerWeek(weekdays) })}
                </span>
              </div>
            </div>
            {daysError ? (
              <p
                id={daysErrorId}
                data-testid="field-error-weekdays"
                className="text-caption text-danger"
              >
                {daysError}
              </p>
            ) : null}
          </fieldset>
          <div className="flex flex-col gap-1.5">
            <label id={busLabelId} htmlFor="slot-bus" className="text-sm font-semibold">
              {t("bus")}
            </label>
            <BusPicker
              id="slot-bus"
              labelId={busLabelId}
              probe={probe}
              value={selected}
              currentBusId={schedule?.bus.id}
              busesWithSlots={busesWithSlots}
              availabilityLabel={when}
              invalid={busError !== undefined}
              describedBy={busError !== undefined ? busErrorId : undefined}
              onChange={(bus) => {
                setSelected(bus);
                setConflict(null);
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
                {busCode && STALE_BUS_CODES.has(busCode) ? (
                  <p className="text-caption text-muted">{t("busRefreshed")}</p>
                ) : null}
              </div>
            ) : null}
          </div>
          <div className="flex items-start gap-3">
            <div className="flex flex-1 flex-col gap-1.5">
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
                  data-testid="slot-price"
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
            <div className="flex flex-1 flex-col gap-1.5">
              <p className="text-sm font-medium">{t("status")}</p>
              <button
                type="button"
                role="switch"
                aria-checked={active}
                data-testid="slot-active"
                onClick={() => {
                  setValue("active", !active, { shouldDirty: true });
                }}
                className="flex min-h-field items-center gap-3 self-start rounded-field text-[15px] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
              >
                <SwitchTrack on={active} />
                {active ? tSlot("on") : tSlot("off")}
              </button>
            </div>
          </div>
          {schedule ? (
            <p
              data-testid="slot-edit-note"
              className="flex items-start gap-2.5 rounded-field border border-divider bg-surface-sunken px-3.5 py-3 text-sm leading-normal text-ink-soft max-lg:text-caption"
            >
              <InfoIcon className="mt-0.5" />
              <span>{t("editNote", { days: HORIZON_DAYS })}</span>
            </p>
          ) : null}
        </fieldset>
        {formError ? (
          <Alert tone="error" data-testid="slot-error">
            {formError}
          </Alert>
        ) : null}
        <div className={cn(DIALOG_ACTIONS, "max-lg:flex-row-reverse max-lg:*:flex-1")}>
          <Button type="submit" size="lg" data-testid="slot-save" disabled={busy} aria-busy={busy}>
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
