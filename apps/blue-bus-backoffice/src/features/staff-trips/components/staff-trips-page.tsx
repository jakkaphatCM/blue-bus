"use client";

import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { errorMessageKey } from "@/features/auth";
import { useTripClock, type TripStep } from "@/features/trips";
import { formatTripDate, type Locale } from "@/lib/format-date";
import { parseApiError } from "@/lib/api-error";
import { useAbility } from "@/lib/casl";
import {
  useMoveTripStatus,
  useStaffTripsForDay,
  useUpcomingStaffTrips,
} from "../api/use-staff-trips";
import { useBangkokToday } from "../hooks/use-bangkok-today";
import { StaffTripList } from "./staff-trip-list";
import { UpcomingTrips } from "./upcoming-trips";

function Skeleton() {
  return (
    <div aria-hidden="true" data-testid="staff-trips-loading" className="flex flex-col gap-2.5">
      {[0, 1, 2].map((i) => (
        <div key={i} className="h-28 animate-pulse rounded-card border border-line bg-surface" />
      ))}
    </div>
  );
}

const NO_TRIPS: never[] = [];

/** `/staff`: "เที่ยวของฉัน", today's covered trips and the one next status step of each. */
export function StaffTripsPage() {
  const t = useTranslations("staffTrips");
  const tRoot = useTranslations();
  const locale = useLocale() as Locale;
  const ability = useAbility();
  const date = useBangkokToday();
  const [province, setProvince] = useState("");
  const query = useStaffTripsForDay(date);
  const upcoming = useUpcomingStaffTrips();
  const move = useMoveTripStatus(date);
  // The depart window opens by the clock: refetch there so the disabled step enables itself.
  useTripClock(query.data ?? NO_TRIPS, query.dataUpdatedAt, () => {
    void query.refetch();
  });

  const failure = move.error ? parseApiError(move.error) : null;
  const failureText = failure
    ? failure.status === 404
      ? t("gone")
      : tRoot(errorMessageKey(failure.code))
    : null;

  return (
    <div className="flex flex-1 flex-col gap-4" data-testid="staff-home">
      <div>
        <h1 className="text-heading font-bold">{t("title")}</h1>
        <p className="text-sm text-muted">{formatTripDate(`${date}T12:00:00+07:00`, locale)}</p>
      </div>
      {failureText ? (
        <Alert tone="error" data-testid="staff-trip-error">
          {failureText}
        </Alert>
      ) : null}
      {query.isPending ? (
        <Skeleton />
      ) : query.data ? (
        query.data.length === 0 ? (
          <p data-testid="staff-trips-empty" className="py-10 text-center text-muted">
            {t("empty")}
          </p>
        ) : (
          <StaffTripList
            trips={query.data}
            province={province}
            onProvince={setProvince}
            busyId={move.isPending ? move.variables.id : null}
            canStep={ability.can("update", "TripStatus")}
            onStep={(id, to: TripStep) => {
              move.mutate({ id, to });
            }}
          />
        )
      ) : (
        <Alert tone="error">
          <div className="flex flex-wrap items-center gap-3">
            <span>{t("loadError")}</span>
            <Button
              intent="outline"
              size="sm"
              onClick={() => {
                void query.refetch();
              }}
            >
              {t("retry")}
            </Button>
          </div>
        </Alert>
      )}
      {upcoming.data ? <UpcomingTrips trips={upcoming.data} /> : null}
    </div>
  );
}
