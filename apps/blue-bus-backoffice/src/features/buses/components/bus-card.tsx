"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import type { BusListItem } from "../types";
import { busHref } from "../utils/bus-form";
import { BusTypeBadge } from "./bus-type-badge";

/** Below md: plate and type, then layout · seats · slots · upcoming trips ("ยังไม่ได้ใช้งาน" when both are 0). */
export function BusCard({ bus }: { bus: BusListItem }) {
  const t = useTranslations("buses.card");
  const unused = bus.activeScheduleCount === 0 && bus.upcomingTripCount === 0;
  return (
    <li>
      <article
        data-testid="bus-card"
        className="relative flex flex-col gap-1.5 rounded-card border border-line bg-surface px-4 py-3.5 focus-within:border-brand"
      >
        <div className="flex items-center justify-between gap-3">
          <Link
            href={busHref(bus.id)}
            className="text-base font-semibold text-ink no-underline after:absolute after:inset-0 after:rounded-card after:content-[''] hover:no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
          >
            {bus.plate}
          </Link>
          <BusTypeBadge type={bus.type} />
        </div>
        <span className="text-sm text-muted tabular-nums">
          {bus.layout} · {t("seats", { count: bus.capacity })} ·{" "}
          {unused ? (
            t("unused")
          ) : (
            <>
              {t("schedules", { count: bus.activeScheduleCount })} ·{" "}
              {t("upcomingTrips", { count: bus.upcomingTripCount })}
            </>
          )}
        </span>
      </article>
    </li>
  );
}
