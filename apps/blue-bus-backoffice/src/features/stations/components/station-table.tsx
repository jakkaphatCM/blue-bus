"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import type { Locale } from "@/lib/format-date";
import { provinceName } from "@/lib/station-label";
import type { AdminStation } from "../types";

/** md and up: station (Thai over English name), province, address, active routes, "ดู". */
export function StationTable({ items }: { items: AdminStation[] }) {
  const t = useTranslations("stations.columns");
  const locale = useLocale() as Locale;
  const th = "px-3.5 pt-3 pb-2.5 text-left text-caption font-semibold whitespace-nowrap text-muted";
  return (
    <div className="overflow-hidden rounded-card border border-line bg-surface px-5 py-2">
      <table className="w-full border-collapse text-sm" data-testid="station-table">
        <thead>
          <tr className="border-b border-line">
            <th scope="col" className={th}>
              {t("station")}
            </th>
            <th scope="col" className={th}>
              {t("province")}
            </th>
            <th scope="col" className={th}>
              {t("address")}
            </th>
            <th scope="col" className={th}>
              {t("activeRoutes")}
            </th>
            <th scope="col" className={th}>
              <span className="sr-only">{t("view")}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {items.map((station) => (
            <tr
              key={station.id}
              data-testid="station-row"
              className="relative border-b border-line align-top last:border-b-0 hover:bg-brand-subtle focus-within:bg-brand-subtle"
            >
              <td className="px-3.5 py-3">
                {/* The link covers the whole row (after:inset-0 on the relative <tr>). */}
                <Link
                  href={`/admin/stations/${station.id}`}
                  className="text-base font-semibold text-ink no-underline after:absolute after:inset-0 after:content-[''] hover:no-underline focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand"
                >
                  {station.nameTh}
                </Link>
                {station.nameEn ? (
                  <div lang="en" className="text-caption text-muted">
                    {station.nameEn}
                  </div>
                ) : null}
              </td>
              <td className="px-3.5 py-3 whitespace-nowrap">{provinceName(station, locale)}</td>
              <td className="max-w-[20.625rem] px-3.5 py-3 text-muted">{station.address}</td>
              <td className="px-3.5 py-3 tabular-nums">{station.activeRouteCount}</td>
              <td aria-hidden="true" className="px-3.5 py-3 font-semibold text-brand">
                {t("view")}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
