import { useTranslations } from "next-intl";
import { Button } from "@/components/button";
import { formatTime, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import type { NotAssignableReason, PickerTrip } from "../types";
import { pickerRowState } from "../utils/staff";
import { Spinner } from "./spinner";

const UNAVAILABLE_KEY: Record<NotAssignableReason, string> = {
  cancelled: "cancelledUnavailable",
  completed: "completedUnavailable",
  past: "pastUnavailable",
};

export interface TripPickerRowProps {
  trip: PickerTrip;
  locale: Locale;
  /** This row's assign call is running: spinner, button disabled. */
  pending: boolean;
  /** The staff member is inactive: nothing can be assigned. */
  disabled?: boolean;
  onAssign: () => void;
}

/** One trip of the picker's day (S4, S10); what it offers comes from `pickerRowState`. */
export function TripPickerRow({
  trip,
  locale,
  pending,
  disabled = false,
  onAssign,
}: TripPickerRowProps) {
  const t = useTranslations("staff.tripPicker");
  const tTrips = useTranslations("staff.trips");
  const state = pickerRowState(trip);
  const off = state === "unavailable";
  const time = formatTime(trip.departureAt);
  const route = routeLabel(trip.origin, trip.destination, locale);
  return (
    <li
      data-testid="trip-picker-row"
      data-state={state}
      className="flex flex-wrap items-center gap-x-3.5 gap-y-1.5 border-b border-line p-3 last:border-b-0 lg:flex-nowrap lg:px-3.5"
    >
      <div className={cn("flex-none text-sm tabular-nums lg:w-37.5", off && "text-muted")}>
        <b className="text-lead">{time}</b> → {formatTime(trip.arrivalAt)}
      </div>
      <div className="flex min-w-0 flex-1 flex-col gap-0.5 text-sm leading-snug">
        <span className={cn("text-lead font-semibold", off && "text-muted")}>{route}</span>
        <span className="text-caption text-muted">{tTrips("bus", { plate: trip.busPlate })}</span>
      </div>
      <div className="flex flex-none items-center justify-end max-lg:w-full">
        {state === "assign" ? (
          <Button
            intent="outline"
            size="sm"
            disabled={pending || disabled}
            aria-busy={pending}
            aria-label={t("assignLabel", { time, route })}
            data-testid="trip-picker-assign"
            onClick={onAssign}
          >
            {pending ? <Spinner className="text-brand" /> : null}
            {t("assign")}
          </Button>
        ) : state === "assigned" ? (
          <span className="text-sm font-semibold text-[#166534]">{t("assigned")}</span>
        ) : state === "covered" ? (
          <span className="max-w-42.5 text-right text-caption leading-snug text-[#1e40af]">
            {t("covered")}
          </span>
        ) : (
          <span className="max-w-37.5 text-right text-caption leading-snug text-muted">
            {t(UNAVAILABLE_KEY[trip.notAssignableReason ?? "past"])}
          </span>
        )}
      </div>
    </li>
  );
}
