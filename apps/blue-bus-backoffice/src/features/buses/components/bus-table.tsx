"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import type { BusListItem } from "../types";
import { busHref } from "../utils/bus-form";
import { BusTypeBadge } from "./bus-type-badge";

/** md and up: plate, type, layout, seats, active slots, upcoming trips, "ดู". */
export function BusTable({ items }: { items: BusListItem[] }) {
  const t = useTranslations("buses");
  const th = "px-3.5 pt-3 pb-2.5 text-left text-caption font-semibold whitespace-nowrap text-muted";
  return (
    <div className="overflow-hidden rounded-card border border-line bg-surface px-5 py-2">
      <table className="w-full border-collapse text-sm" data-testid="bus-table">
        <thead>
          <tr className="border-b border-line">
            <th scope="col" className={th}>
              {t("columns.plate")}
            </th>
            <th scope="col" className={th}>
              {t("columns.type")}
            </th>
            <th scope="col" className={th}>
              {t("columns.layout")}
            </th>
            <th scope="col" className={th}>
              {t("columns.seats")}
            </th>
            <th scope="col" className={th}>
              {t("columns.schedules")}
            </th>
            <th scope="col" className={th}>
              {t("columns.upcomingTrips")}
            </th>
            <th scope="col" className={th}>
              <span className="sr-only">{t("columns.view")}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {items.map((bus) => (
            <tr
              key={bus.id}
              data-testid="bus-row"
              className="relative border-b border-line align-top last:border-b-0 hover:bg-brand-subtle focus-within:bg-brand-subtle"
            >
              <td className="px-3.5 py-3">
                {/* The link covers the whole row (after:inset-0 on the relative <tr>). */}
                <Link
                  href={busHref(bus.id)}
                  className="text-lead font-semibold text-ink no-underline after:absolute after:inset-0 after:content-[''] hover:no-underline focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand"
                >
                  {bus.plate}
                </Link>
              </td>
              <td className="px-3.5 py-3">
                <BusTypeBadge type={bus.type} />
              </td>
              <td className="px-3.5 py-3 whitespace-nowrap tabular-nums">
                {t("layoutValue", { layout: bus.layout, rows: bus.rowCount })}
              </td>
              <td className="px-3.5 py-3 tabular-nums">{bus.capacity}</td>
              <td className="px-3.5 py-3 tabular-nums">{bus.activeScheduleCount}</td>
              <td className="px-3.5 py-3 tabular-nums">{bus.upcomingTripCount}</td>
              <td aria-hidden="true" className="px-3.5 py-3 font-semibold text-brand">
                {t("columns.view")}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
