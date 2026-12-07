"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import type { CoverageRow } from "../types";
import { PageBox } from "./trip-parts";

/**
 * P1 staff box, read-only: the Checkers covering the trip, each by home
 * station or assignment, linking to their staff page where assignments change.
 */
export function TripStaffBox({ coverage }: { coverage: CoverageRow[] }) {
  const t = useTranslations("trips.page.staff");
  const tPreset = useTranslations("staff.preset");
  return (
    <PageBox testId="trip-staff-box">
      <h2 className="mb-1 text-lead font-semibold">{t("title")}</h2>
      {coverage.length === 0 ? (
        <p className="py-2 text-sm text-faint">{t("empty")}</p>
      ) : (
        <ul>
          {coverage.map((c) => (
            <li key={c.staffId} className="border-b border-line last:border-b-0">
              <Link
                href={`/admin/staff/${encodeURIComponent(c.staffId)}`}
                data-testid="trip-staff-row"
                className="flex min-h-touch items-center justify-between gap-2 py-2 text-sm font-normal text-ink no-underline hover:text-brand hover:no-underline"
              >
                <span className="min-w-0">
                  {c.name} <span className="text-caption text-faint">{tPreset(c.preset)}</span>
                </span>
                <span className="flex-none text-caption text-faint">
                  {t(`via.${c.via}`)} <span aria-hidden="true">↗</span>
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
      <p className="mt-1.5 text-caption text-faint">{t("note")}</p>
    </PageBox>
  );
}
