"use client";

import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { errorMessageKey } from "@/features/auth";
import { formatTime, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import type { AdminTrip } from "../types";
import type { WriteErrorView } from "../utils/staff";

/**
 * A failed write, in place (S5 right): the translated code, plus "the list was
 * updated" when the data changed under us (the hooks have already refetched).
 */
export function WriteErrorAlert({
  view,
  trip,
  locale,
  testId,
}: {
  view: WriteErrorView;
  /** The trip the write was for: names it when it is no longer assignable. */
  trip?: AdminTrip;
  locale: Locale;
  testId?: string;
}) {
  const t = useTranslations("staff");
  const tRoot = useTranslations();
  let text: string;
  if (view.kind === "notAssignable") {
    const message = trip
      ? t(`tripPicker.notAssignable.${view.reason}`, {
          time: formatTime(trip.departureAt),
          route: routeLabel(trip.origin, trip.destination, locale),
        })
      : tRoot("errors.TRIP_NOT_ASSIGNABLE");
    text = t("errors.withRefresh", { message });
  } else {
    const message = tRoot(errorMessageKey(view.code));
    text = view.refreshed ? t("errors.withRefresh", { message }) : message;
  }
  return (
    <Alert tone="error" data-testid={testId}>
      {text}
    </Alert>
  );
}
