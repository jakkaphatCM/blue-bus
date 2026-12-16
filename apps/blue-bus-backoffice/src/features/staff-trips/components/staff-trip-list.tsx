"use client";

import { useLocale, useTranslations } from "next-intl";
import { Dropdown, type DropdownOption } from "@/components/dropdown";
import type { TripStep } from "@/features/trips";
import type { Locale } from "@/lib/format-date";
import { provinceLabels } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import type { StaffTripView } from "../types";
import {
  filterByProvince,
  originProvinces,
  resolveProvince,
  showProvinceFilter,
} from "../utils/staff-trips";
import { StaffTripRow } from "./staff-trip-row";

export interface StaffTripListProps {
  trips: StaffTripView[];
  /** The chosen origin province; "" for all. */
  province: string;
  onProvince: (province: string) => void;
  /** The trip whose status write is in flight. */
  busyId: string | null;
  canStep: boolean;
  onStep: (id: string, to: TripStep) => void;
}

const COLUMNS = ["time", "route", "sold", "checkIn", "status", "action"] as const;

/** Fixed widths for every column but the route, so the today and upcoming tables line up. */
const COLUMN_WIDTH: Record<(typeof COLUMNS)[number], string> = {
  time: "w-30",
  route: "",
  sold: "w-20",
  checkIn: "w-36",
  status: "w-28",
  action: "w-32",
};

/** C2 header: เวลา | เส้นทาง | ขาย | เช็กอิน | สถานะ | (the step column, named for screen readers only). */
export function StaffTripTableHead() {
  const t = useTranslations("staffTrips");
  return (
    <thead>
      <tr className="border-b border-line">
        {COLUMNS.map((c) => (
          <th
            key={c}
            scope="col"
            className={cn(
              "bg-page px-3.5 py-3 text-left text-caption font-semibold whitespace-nowrap text-muted",
              COLUMN_WIDTH[c],
            )}
          >
            {c === "action" ? (
              <span className="sr-only">{t("columns.action")}</span>
            ) : (
              t(`columns.${c}`)
            )}
          </th>
        ))}
      </tr>
    </thead>
  );
}

/** Cards on mobile (P7), a table from md (P8); a dropdown by origin province when there are several. */
export function StaffTripList({
  trips,
  province,
  onProvince,
  busyId,
  canStep,
  onStep,
}: StaffTripListProps) {
  const t = useTranslations("staffTrips");
  const locale = useLocale() as Locale;
  const labels = provinceLabels(
    trips.map((t) => t.origin),
    locale,
  );
  const filtered = filterByProvince(trips, resolveProvince(province, trips));
  const options: DropdownOption[] = [
    { value: "", label: t("allProvinces") },
    ...originProvinces(trips, locale).map((p) => ({ value: p, label: labels.get(p) ?? p })),
  ];
  const rows = (layout: "card" | "row") =>
    filtered.map((trip) => (
      <StaffTripRow
        key={`${layout}-${trip.id}`}
        trip={trip}
        layout={layout}
        busy={busyId === trip.id}
        canStep={canStep}
        onStep={(to) => {
          onStep(trip.id, to);
        }}
      />
    ));
  return (
    <div className="flex flex-col gap-3">
      {showProvinceFilter(trips) ? (
        <Dropdown
          aria-label={t("provinceFilter")}
          data-testid="staff-province-filter"
          value={resolveProvince(province, trips)}
          options={options}
          onChange={onProvince}
          wrapperClassName="md:self-end md:w-64"
        />
      ) : null}
      <ul className="flex flex-col gap-2.5 md:hidden" data-testid="staff-trip-cards">
        {rows("card")}
      </ul>
      <div className="overflow-x-auto rounded-card border border-line bg-surface max-md:hidden">
        <table className="w-full border-collapse text-sm" data-testid="staff-trip-table">
          <StaffTripTableHead />
          <tbody>{rows("row")}</tbody>
        </table>
      </div>
    </div>
  );
}
