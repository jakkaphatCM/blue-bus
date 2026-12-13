"use client";

import { useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { errorMessageKey } from "@/features/auth";
import { parseApiError, type ApiError } from "@/lib/api-error";
import { blockReasonKey, catalogueBlockReason } from "@/lib/catalogue-block";
import { useRouteList, useRouteStations, useUpdateRouteStations } from "../api/use-routes";
import type { RouteDetail } from "../types";
import {
  destinationHint,
  routeFormSchema,
  routeFormState,
  routeSubmitErrors,
  withCurrentEnds,
  type RouteField,
  type RouteFormValues,
} from "../utils/route-form";
import { blockCount } from "../utils/route-status";
import { RouteStationPickers } from "./route-station-pickers";
import { Spinner } from "./spinner";

/**
 * Change the origin or destination of a route with no trips and no slots
 * (`stationsEditable`). A route that gained history meanwhile answers
 * `ROUTE_STATIONS_LOCKED`, shown with its reason.
 */
export function EditRouteStationsDialog({
  route,
  onClose,
}: {
  route: RouteDetail;
  onClose: () => void;
}) {
  const t = useTranslations("routes.form");
  const tRoot = useTranslations();
  const titleId = useId();
  const originRef = useRef<HTMLButtonElement>(null);
  const stations = useRouteStations();
  const routes = useRouteList();
  const update = useUpdateRouteStations(route.id);
  const [values, setValues] = useState<RouteFormValues>({
    originId: route.origin.id,
    destinationId: route.destination.id,
  });
  const [errors, setErrors] = useState<Partial<Record<RouteField, string>>>({});
  const [rootError, setRootError] = useState<ApiError | null>(null);
  const busy = update.isPending;
  // An inactive current end is missing from the active list: keep it pickable so the picker is not blank.
  const stationList = stations.data
    ? withCurrentEnds(stations.data, [route.origin, route.destination])
    : [];
  const state = routeFormState(
    stationList,
    values.originId,
    values.destinationId,
    routes.data?.items ?? [],
    route.id,
  );

  const rootText = (() => {
    if (!rootError) return null;
    const reason = catalogueBlockReason(rootError);
    if (reason) return tRoot(blockReasonKey(reason), { count: blockCount(route, reason) });
    return tRoot(errorMessageKey(rootError.code));
  })();

  const submit = async () => {
    if (busy) return;
    setRootError(null);
    const parsed = routeFormSchema.safeParse(values);
    if (!parsed.success) {
      const next: Partial<Record<RouteField, string>> = {};
      for (const issue of parsed.error.issues) next[issue.path[0] as RouteField] = issue.message;
      setErrors(next);
      return;
    }
    if (state.sameStation || state.exists) return;
    if (values.originId === route.origin.id && values.destinationId === route.destination.id) {
      onClose();
      return;
    }
    try {
      await update.mutateAsync(parsed.data);
      onClose();
    } catch (raw) {
      const error = parseApiError(raw);
      const result = routeSubmitErrors(error);
      setErrors(result.fields);
      setRootError(result.rootCode ? error : null);
    }
  };

  return (
    <ModalDialog
      busy={busy}
      onClose={onClose}
      initialFocusRef={originRef}
      labelledBy={titleId}
      testId="route-edit-stations-dialog"
      className="lg:w-130"
    >
      <h2 id={titleId} className="text-xl font-bold">
        {t("editTitle")}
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
        <RouteStationPickers
          stations={stationList}
          originId={values.originId}
          destinationId={values.destinationId}
          errors={{
            originId: errors.originId,
            destinationId: destinationHint(errors.destinationId, state),
          }}
          disabled={busy || stations.isPending}
          onChange={(field, value) => {
            setValues((prev) => ({ ...prev, [field]: value }));
            setErrors((prev) => ({ ...prev, [field]: undefined }));
          }}
          originRef={originRef}
        />
        <p className="text-caption text-muted">{t("activeOnly")}</p>
        {rootText ? (
          <Alert tone="error" data-testid="route-form-error">
            {rootText}
          </Alert>
        ) : null}
        <div className={DIALOG_ACTIONS}>
          <Button
            type="submit"
            size="lg"
            data-testid="route-edit-stations-submit"
            disabled={busy}
            aria-busy={busy}
          >
            {busy ? <Spinner /> : null}
            {t("save")}
          </Button>
          <Button
            intent="outline"
            size="lg"
            data-testid="route-edit-stations-cancel"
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
