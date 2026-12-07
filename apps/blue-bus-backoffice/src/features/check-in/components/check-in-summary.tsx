"use client";

import type { ReactNode } from "react";
import { useTranslations } from "next-intl";

/** "12 / 18 คนเช็กอินแล้ว" with the progress bar; `note` is the "N left" line. */
export function CheckInSummary({
  checkedIn,
  total,
  note,
}: {
  checkedIn: number;
  total: number;
  note?: ReactNode;
}) {
  const t = useTranslations("checkIn");
  const pct = total > 0 ? Math.min(100, Math.round((checkedIn / total) * 100)) : 0;
  return (
    <div data-testid="check-in-summary">
      <p className="whitespace-nowrap tabular-nums">
        <b className="text-heading font-bold">{checkedIn}</b>{" "}
        <span className="text-muted">{t("summaryRest", { total })}</span>
      </p>
      <div
        role="progressbar"
        aria-valuemin={0}
        aria-valuemax={Math.max(total, 1)}
        aria-valuenow={checkedIn}
        aria-label={t("summary", { done: checkedIn, total })}
        className="mt-1.5 h-2 overflow-hidden rounded-full bg-surface-sunken"
      >
        <div
          className="h-full rounded-full bg-success-border"
          style={{ width: `${String(pct)}%` }}
        />
      </div>
      {note ? <p className="mt-2 text-caption text-muted">{note}</p> : null}
    </div>
  );
}
