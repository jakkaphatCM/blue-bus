"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import type { ReactNode } from "react";
import { Button } from "@/components/button";
import { formatCurrency } from "@/lib/format-currency";
import { formatDepartureTime, type Locale } from "@/lib/format-date";
import type { BusType, TripOpsView } from "../types";
import { splitPlate } from "../utils/bus-label";
import { BusName } from "./bus-name";
import { EditIcon } from "./icons";
import { PageBox } from "./trip-parts";
import { schedulesHref } from "./view-switch";

function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <>
      <dt className="text-faint">{label}</dt>
      <dd className="min-w-0">{children}</dd>
    </>
  );
}

/**
 * P1 trip info card: departure, arrival, bus, price and, for a slot trip, a
 * link to its timetable. "แก้ไข" (scheduled trips only) opens the edit dialog.
 */
export function TripInfoCard({
  trip,
  busType,
  onEdit,
}: {
  trip: Pick<
    TripOpsView,
    | "status"
    | "departureAt"
    | "arrivalAt"
    | "busPlate"
    | "capacity"
    | "price"
    | "scheduleId"
    | "origin"
    | "destination"
  >;
  /** From the bus list; the trip answer has no type. */
  busType: BusType | undefined;
  onEdit: () => void;
}) {
  const t = useTranslations("trips.page.info");
  const tBus = useTranslations("trips.bus");
  const locale = useLocale() as Locale;
  const { number, province } = splitPlate(trip.busPlate);
  return (
    <PageBox testId="trip-info-card">
      <div className="mb-2 flex items-center justify-between gap-2">
        <h2 className="text-lead font-semibold">{t("title")}</h2>
        {trip.status === "scheduled" ? (
          <Button intent="outline" size="sm" data-testid="trip-edit-open" onClick={onEdit}>
            <EditIcon className="size-4" />
            {t("edit")}
          </Button>
        ) : null}
      </div>
      <dl className="grid grid-cols-[90px_minmax(0,1fr)] gap-x-2.5 gap-y-1.5 text-sm">
        <Row label={t("departs")}>
          <b>{formatDepartureTime(trip.departureAt, locale)}</b>
        </Row>
        <Row label={t("arrives")}>{formatDepartureTime(trip.arrivalAt, locale)}</Row>
        <Row label={t("bus")}>
          {busType ? (
            <BusName bus={{ plate: trip.busPlate, type: busType, capacity: trip.capacity }} />
          ) : (
            <span>
              <b className="font-bold">{number}</b>
              {province ? <span className="ml-1 text-xs text-faint">{province}</span> : null}
              {" · "}
              {tBus("seats", { count: trip.capacity })}
            </span>
          )}
        </Row>
        <Row label={t("price")}>{formatCurrency(Number(trip.price))}</Row>
        {trip.scheduleId !== null ? (
          <Row label={t("slot")}>
            <Link
              href={schedulesHref({
                province: trip.origin.province,
                to: trip.destination.province,
              })}
              data-testid="trip-slot-link"
              className="text-sm font-semibold"
            >
              {t("slotLink")} <span aria-hidden="true">↗</span>
            </Link>
          </Row>
        ) : null}
      </dl>
    </PageBox>
  );
}
