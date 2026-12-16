"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import type { Locale } from "@/lib/format-date";
import { provinceName } from "@/lib/station-label";
import type { AdminStation } from "../types";

/** Below md: name and active-route count, then province · English name, then the address. */
export function StationCard({ station }: { station: AdminStation }) {
  const t = useTranslations("stations.card");
  const locale = useLocale() as Locale;
  return (
    <li>
      <article
        data-testid="station-card"
        className="relative flex flex-col gap-1.5 rounded-card border border-line bg-surface px-4 py-3.5 focus-within:border-brand"
      >
        <div className="flex items-center justify-between gap-2">
          <Link
            href={`/admin/stations/${station.id}`}
            className="text-base font-semibold text-ink no-underline after:absolute after:inset-0 after:rounded-card after:content-[''] hover:no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
          >
            {station.nameTh}
          </Link>
          <span className="text-sm whitespace-nowrap text-muted tabular-nums">
            {t("routes", { count: station.activeRouteCount })}
          </span>
        </div>
        <span className="text-sm text-muted">
          {provinceName(station, locale)}
          {station.nameEn ? (
            <>
              {" · "}
              <span lang="en">{station.nameEn}</span>
            </>
          ) : null}
        </span>
        <span className="text-sm text-muted">{station.address}</span>
      </article>
    </li>
  );
}
