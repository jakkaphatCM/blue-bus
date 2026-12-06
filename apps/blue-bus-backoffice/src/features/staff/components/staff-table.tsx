"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { homeStationSummary } from "../utils/staff";
import type { StaffMember } from "../types";
import { PresetPill } from "./preset-pill";

export function StaffTable({ items }: { items: StaffMember[] }) {
  const t = useTranslations("staff");
  const locale = useLocale() as "th" | "en";
  const th =
    "bg-page px-3.5 py-3 text-left text-caption font-semibold whitespace-nowrap text-muted";
  return (
    <div className="overflow-hidden rounded-card border border-line bg-surface">
      <table className="w-full border-collapse text-sm" data-testid="staff-table">
        <thead>
          <tr className="border-b border-line">
            <th scope="col" className={th}>
              {t("columns.name")}
            </th>
            <th scope="col" className={th}>
              {t("columns.email")}
            </th>
            <th scope="col" className={th}>
              {t("columns.preset")}
            </th>
            <th scope="col" className={th}>
              {t("columns.homeStations")}
            </th>
            <th scope="col" className={`${th} text-right`}>
              {t("columns.extraTrips")}
            </th>
          </tr>
        </thead>
        <tbody>
          {items.map((member) => {
            const home = homeStationSummary(member, locale);
            return (
              <tr
                key={member.id}
                data-testid="staff-row"
                className="relative border-b border-line align-top last:border-b-0 hover:bg-brand-subtle focus-within:bg-brand-subtle"
              >
                <td className="px-3.5 py-3.5">
                  {/* The link covers the whole row (after:inset-0 on the relative <tr>). */}
                  <Link
                    href={`/admin/staff/${member.id}`}
                    className="font-bold text-ink no-underline after:absolute after:inset-0 after:content-[''] hover:no-underline focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand"
                  >
                    {member.name}
                  </Link>
                </td>
                <td className="px-3.5 py-3.5 text-caption break-all text-muted">{member.email}</td>
                <td className="px-3.5 py-3.5">
                  <PresetPill preset={member.preset} />
                </td>
                <td className="px-3.5 py-3.5">
                  {home === "all" ? (
                    <span className="text-caption text-muted">{t("homeSummary.all")}</span>
                  ) : home === "none" ? (
                    <span className="font-semibold text-warn-foreground">
                      {t("homeSummary.none")}
                    </span>
                  ) : (
                    home.map((label) => <div key={label}>{label}</div>)
                  )}
                </td>
                <td className="px-3.5 py-3.5 text-right tabular-nums">
                  {member.preset === "supervisor" ? (
                    <span className="text-caption text-muted">–</span>
                  ) : (
                    member.upcomingTrips
                  )}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
