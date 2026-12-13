"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState, type Ref } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { RouteLabel } from "@/components/route-arrow";
import { errorMessageKey } from "@/features/auth";
import { parseApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import { useCreateRoute, useRouteList, useRouteStations } from "../api/use-routes";
import type { RouteCreated, RouteListItem, RouteStationOption } from "../types";
import {
  destinationHint,
  routeFormSchema,
  routeFormState,
  routeSubmitErrors,
  type RouteField,
} from "../utils/route-form";
import { RouteStationPickers } from "./route-station-pickers";
import { Spinner } from "./spinner";

export interface CreateRouteValues {
  originId: string;
  destinationId: string;
  createReverse: boolean;
}

export interface CreateRouteFieldsProps {
  /** The active stations. */
  stations: readonly RouteStationOption[];
  /** Every route of both statuses: the duplicate and return-route checks. */
  routes: readonly RouteListItem[];
  values: CreateRouteValues;
  /** `fieldErrors.*` codes from the schema or the server. */
  errors: Partial<Record<RouteField, string>>;
  disabled: boolean;
  onChange: (patch: Partial<CreateRouteValues>) => void;
  originRef?: Ref<HTMLButtonElement>;
}

/**
 * The pickers, then "สร้างขากลับด้วย" (ticked by default) with a preview of the
 * return route, or "มีขากลับแล้ว" when it exists. The same station twice and a
 * route that exists are flagged under the destination as soon as both are picked.
 */
export function CreateRouteFields({
  stations,
  routes,
  values,
  errors,
  disabled,
  onChange,
  originRef,
}: CreateRouteFieldsProps) {
  const t = useTranslations("routes.form");
  const locale = useLocale() as Locale;
  const state = routeFormState(stations, values.originId, values.destinationId, routes);
  const origin = stations.find((s) => s.id === values.originId);
  const destination = stations.find((s) => s.id === values.destinationId);
  const preview =
    origin && destination && !state.sameStation ? (
      <RouteLabel origin={destination} destination={origin} locale={locale} />
    ) : null;

  return (
    <>
      <RouteStationPickers
        stations={stations}
        originId={values.originId}
        destinationId={values.destinationId}
        errors={{
          originId: errors.originId,
          destinationId: destinationHint(errors.destinationId, state),
        }}
        disabled={disabled}
        onChange={(field, value) => {
          onChange({ [field]: value });
        }}
        originRef={originRef}
      />
      {state.reverseExists ? (
        <div data-testid="route-reverse-exists" className="flex flex-col gap-0.5 text-lead">
          <span className="font-semibold">{t("reverseExists")}</span>
          {preview ? (
            <span className="text-caption text-muted">
              {t.rich("reverseExistsHint", { route: () => preview })}
            </span>
          ) : null}
        </div>
      ) : (
        <label className="flex cursor-pointer items-start gap-2.5 text-lead leading-normal">
          <input
            type="checkbox"
            data-testid="route-create-reverse"
            checked={values.createReverse}
            disabled={disabled}
            onChange={(e) => {
              onChange({ createReverse: e.target.checked });
            }}
            className="mt-0.5 size-5 flex-none accent-brand"
          />
          <span className="flex flex-col gap-0.5">
            <span>{t("createReverse")}</span>
            {preview ? (
              <span className="text-caption text-muted">
                {t.rich("reversePreview", { route: () => preview })}
              </span>
            ) : null}
          </span>
        </label>
      )}
      <p className="text-caption text-muted max-md:hidden">{t("activeOnly")}</p>
    </>
  );
}

const EMPTY: CreateRouteValues = { originId: "", destinationId: "", createReverse: true };

/** "เพิ่มเส้นทาง": origin, destination and the return route; a sheet below lg. */
export function CreateRouteDialog({
  onClose,
  onCreated,
}: {
  onClose: () => void;
  /** The new route: the caller opens its page. */
  onCreated: (route: RouteCreated) => void;
}) {
  const t = useTranslations("routes.form");
  const tRoot = useTranslations();
  const titleId = useId();
  const originRef = useRef<HTMLButtonElement>(null);
  const stations = useRouteStations();
  const routes = useRouteList();
  const create = useCreateRoute();
  const [values, setValues] = useState<CreateRouteValues>(EMPTY);
  const [errors, setErrors] = useState<Partial<Record<RouteField, string>>>({});
  const [rootCode, setRootCode] = useState<string | null>(null);
  const busy = create.isPending;
  const stationList = stations.data ?? [];
  const routeList = routes.data?.items ?? [];

  const change = (patch: Partial<CreateRouteValues>) => {
    setValues((prev) => ({ ...prev, ...patch }));
    // A changed picker drops its old error; the reverse tick has none.
    setErrors((prev) => ({
      originId: "originId" in patch ? undefined : prev.originId,
      destinationId: "destinationId" in patch ? undefined : prev.destinationId,
    }));
  };

  const submit = async () => {
    if (busy) return;
    setRootCode(null);
    const parsed = routeFormSchema.safeParse(values);
    if (!parsed.success) {
      const next: Partial<Record<RouteField, string>> = {};
      for (const issue of parsed.error.issues) next[issue.path[0] as RouteField] = issue.message;
      setErrors(next);
      return;
    }
    const state = routeFormState(stationList, values.originId, values.destinationId, routeList);
    if (state.sameStation || state.exists) return;
    try {
      onCreated(
        await create.mutateAsync({
          ...parsed.data,
          createReverse: values.createReverse && !state.reverseExists,
        }),
      );
    } catch (raw) {
      const result = routeSubmitErrors(parseApiError(raw));
      setErrors(result.fields);
      setRootCode(result.rootCode);
    }
  };

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={originRef}
      labelledBy={titleId}
      testId="route-create-dialog"
      className="lg:w-130"
    >
      <h2 id={titleId} className="text-xl font-bold">
        {t("createTitle")}
      </h2>
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void submit();
        }}
        className="flex flex-col gap-3.5"
      >
        {stations.isError ? (
          <Alert tone="error">
            <div className="flex flex-wrap items-center gap-3">
              <span>{t("stationsLoadError")}</span>
              <Button intent="outline" size="sm" onClick={() => void stations.refetch()}>
                {t("retry")}
              </Button>
            </div>
          </Alert>
        ) : null}
        {stations.data && stationList.length === 0 ? (
          <p className="text-sm text-muted">{t("noStations")}</p>
        ) : null}
        <CreateRouteFields
          stations={stationList}
          routes={routeList}
          values={values}
          errors={errors}
          disabled={busy || stations.isPending}
          onChange={change}
          originRef={originRef}
        />
        {rootCode ? (
          <Alert tone="error" data-testid="route-form-error">
            {tRoot(errorMessageKey(rootCode))}
          </Alert>
        ) : null}
        <div className={DIALOG_ACTIONS}>
          <Button
            type="submit"
            size="lg"
            data-testid="route-create-submit"
            disabled={busy}
            aria-busy={busy}
            className="lg:whitespace-nowrap"
          >
            {busy ? <Spinner /> : null}
            {t("submitCreate")}
          </Button>
          <Button
            intent="outline"
            size="lg"
            data-testid="route-create-cancel"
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
