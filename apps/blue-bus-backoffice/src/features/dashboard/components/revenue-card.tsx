import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { formatCurrency } from "@/lib/format-currency";
import type { Dashboard } from "../types";
import { DashboardCard } from "./card-states";

const ROW = "flex flex-col gap-0.5 lg:flex-row lg:items-baseline lg:justify-between lg:gap-3";
const LABEL = "text-caption text-muted lg:text-sm lg:text-ink";

/**
 * Revenue by payment date (A1: three rows; A2v2: today large, then the last
 * 7 days and all time side by side). Money arrives as strings ("650.00").
 */
export function RevenueCard({
  revenue,
  placeholder,
}: {
  revenue: Dashboard["revenue"] | undefined;
  placeholder?: ReactNode;
}) {
  const t = useTranslations("dashboard.revenue");
  const baht = (value: string) => formatCurrency(Number(value));

  return (
    <DashboardCard title={t("title")}>
      <p className="-mt-1 text-xs text-faint">{t("scope")}</p>
      {revenue ? (
        <dl className="grid grid-cols-2 lg:grid-cols-1">
          <div
            className={`${ROW} col-span-2 pb-3 lg:col-span-1 lg:border-b lg:border-line lg:py-2.5`}
          >
            <dt className={LABEL}>{t("today")}</dt>
            <dd
              data-testid="dashboard-revenue-today"
              className="text-[28px] leading-tight font-bold tabular-nums lg:text-lg"
            >
              {baht(revenue.today)}
            </dd>
          </div>
          <div
            className={`${ROW} border-t border-line pt-3 pr-3.5 lg:border-t-0 lg:border-b lg:py-2.5 lg:pr-0`}
          >
            <dt className={LABEL}>{t("last7")}</dt>
            <dd
              data-testid="dashboard-revenue-last7"
              className="text-base font-bold tabular-nums lg:text-lg"
            >
              {baht(revenue.last7Days)}
            </dd>
          </div>
          <div
            className={`${ROW} border-t border-l border-line pt-3 pl-3.5 lg:border-0 lg:pt-2.5 lg:pl-0`}
          >
            <dt className={LABEL}>{t("all")}</dt>
            <dd
              data-testid="dashboard-revenue-all"
              className="text-base font-bold tabular-nums lg:text-lg"
            >
              {baht(revenue.allTime)}
            </dd>
          </div>
        </dl>
      ) : (
        placeholder
      )}
    </DashboardCard>
  );
}
