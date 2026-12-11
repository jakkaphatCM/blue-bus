import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import type { Dashboard } from "../types";
import { DashboardCard } from "./card-states";

/**
 * Today's check-ins across today's non-cancelled trips (the Staff home's
 * counter). No link: the card is a figure, not a way into a trip.
 */
export function CheckInCard({
  checkInToday,
  placeholder,
}: {
  checkInToday: Dashboard["checkInToday"] | undefined;
  placeholder?: ReactNode;
}) {
  const t = useTranslations("dashboard.checkIn");
  if (!checkInToday) {
    return (
      <DashboardCard title={t("title")} testId="dashboard-checkin">
        {placeholder}
      </DashboardCard>
    );
  }
  const { checkedIn, expected, trips } = checkInToday;
  const percent = expected > 0 ? Math.min(100, Math.round((checkedIn * 100) / expected)) : 0;

  return (
    <DashboardCard title={t("title")} testId="dashboard-checkin">
      {trips === 0 ? (
        <p className="text-sm text-muted">{t("none")}</p>
      ) : (
        <>
          <div className="flex items-baseline justify-between gap-3">
            <p className="text-lead text-muted tabular-nums">
              {t.rich("count", {
                checkedIn,
                expected,
                strong: (chunks) => (
                  <strong className="text-[28px] font-bold text-ink lg:text-[30px]">
                    {chunks}
                  </strong>
                ),
              })}
            </p>
            <span className="text-sm font-semibold text-success-foreground tabular-nums lg:hidden">
              {percent}%
            </span>
          </div>
          <div
            role="progressbar"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={percent}
            aria-label={t("progress", { percent })}
            className="h-2 overflow-hidden rounded-full bg-line"
          >
            <div
              className="h-full rounded-full bg-success"
              style={{ width: `${String(percent)}%` }}
            />
          </div>
          <p className="text-xs text-faint">{t("trips", { trips })}</p>
        </>
      )}
    </DashboardCard>
  );
}
