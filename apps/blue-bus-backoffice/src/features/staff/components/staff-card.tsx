"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { homeStationSummary } from "../utils/staff";
import type { StaffMember } from "../types";
import { PresetPill } from "./preset-pill";

export function StaffCard({ member }: { member: StaffMember }) {
  const t = useTranslations("staff");
  const locale = useLocale() as "th" | "en";
  const home = homeStationSummary(member, locale);
  return (
    <li>
      <article
        data-testid="staff-card"
        className="relative flex flex-col gap-2.5 rounded-card border border-line bg-surface p-4 focus-within:border-brand"
      >
        <div className="flex items-center justify-between gap-2">
          <Link
            href={`/admin/staff/${member.id}`}
            className="text-lead font-bold text-ink no-underline after:absolute after:inset-0 after:rounded-card after:content-[''] hover:no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
          >
            {member.name}
          </Link>
          <PresetPill preset={member.preset} />
        </div>
        <span className="-mt-1.5 text-sm break-all text-muted">{member.email}</span>
        {home === "all" ? (
          <span className="text-sm text-muted">{t("homeSummary.allCard")}</span>
        ) : (
          <>
            {home === "none" ? (
              <span className="text-sm font-semibold text-warn-foreground">
                {t("homeSummary.noneCard")}
              </span>
            ) : (
              <span className="text-sm">{home.join(", ")}</span>
            )}
            {/* The mockup omits the trips line when there are none. */}
            {member.upcomingTrips > 0 ? (
              <span className="text-sm text-muted tabular-nums">
                {t("columns.extraTrips")}{" "}
                <b className="text-base font-bold text-ink">{member.upcomingTrips}</b>
              </span>
            ) : null}
          </>
        )}
      </article>
    </li>
  );
}
