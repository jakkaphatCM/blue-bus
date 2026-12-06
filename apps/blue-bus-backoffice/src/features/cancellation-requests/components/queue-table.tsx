"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { formatCurrency } from "@/lib/format-currency";
import { cn } from "@/lib/utils";
import type { CancellationQueueItem, CancellationTab } from "../types";
import { formatDateTime, formatDepartureTime } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { decidedAtOf, decidedBy, departureUrgency } from "../utils/queue";
import { HistoryBadge, ResultBadge } from "./queue-badges";

type Locale = "th" | "en";

export function DepartureLine({ item, locale }: { item: CancellationQueueItem; locale: Locale }) {
  const t = useTranslations("cancellations");
  const { departureAt } = item.firstLeg.trip;
  const text = formatDepartureTime(departureAt, locale);
  // Only a pending request still has a departure to count down to.
  if (item.request.status !== "pending") return <span className="text-muted">{text}</span>;
  const urgency = departureUrgency(departureAt, item.serverTime);
  return (
    <span className={cn(urgency.soon ? "font-semibold text-warn-foreground" : "text-muted")}>
      {text} · {t(`urgency.${urgency.label.unit}`, { n: urgency.label.value })}
    </span>
  );
}

function DecidedByCell({ item, locale }: { item: CancellationQueueItem; locale: Locale }) {
  const t = useTranslations("cancellations.decidedBy");
  const by = decidedBy(item.request.status, item.decidedByName);
  return (
    <>
      {decidedAtOf(item) ? formatDateTime(decidedAtOf(item) ?? "", locale) : "—"}
      <br />
      {by === null ? "—" : by.kind === "customer" ? t("customer") : t("admin", { name: by.name })}
    </>
  );
}

export function QueueTable({
  items,
  tab,
}: {
  items: CancellationQueueItem[];
  tab: CancellationTab;
}) {
  const t = useTranslations("cancellations");
  const locale = useLocale() as Locale;
  const pending = tab === "pending";
  const th =
    "bg-page px-3.5 py-3 text-left text-caption font-semibold whitespace-nowrap text-muted";
  return (
    <div className="overflow-hidden rounded-card border border-line bg-surface">
      <table className="w-full border-collapse text-sm" data-testid="cancellation-table">
        <thead>
          <tr className="border-b border-line">
            <th scope="col" className={th}>
              {t("columns.booking")}
            </th>
            <th scope="col" className={th}>
              {t("columns.customer")}
            </th>
            <th scope="col" className={th}>
              {t("columns.trip")}
            </th>
            <th scope="col" className={th}>
              {t("columns.total")}
            </th>
            <th scope="col" className={th}>
              {t("columns.reason")}
            </th>
            <th scope="col" className={th}>
              {pending ? t("columns.history") : t("columns.result")}
            </th>
            <th scope="col" className={th}>
              {pending ? t("columns.sentAt") : t("columns.decidedAt")}
            </th>
          </tr>
        </thead>
        <tbody>
          {items.map((item) => {
            const { origin, destination } = item.firstLeg.trip;
            const soon =
              pending && departureUrgency(item.firstLeg.trip.departureAt, item.serverTime).soon;
            return (
              <tr
                key={item.request.id}
                data-testid="cancellation-row"
                className={cn(
                  "relative border-b border-line align-top last:border-b-0 hover:bg-brand-subtle focus-within:bg-brand-subtle",
                  soon && "bg-brand-subtle/50",
                )}
              >
                <td className="px-3.5 py-3.5">
                  {/* The link covers the whole row (after:inset-0 on the relative <tr>). */}
                  <Link
                    href={`/admin/cancellations/${item.request.id}`}
                    className="font-bold tracking-widest text-brand-hover tabular-nums no-underline after:absolute after:inset-0 after:content-[''] focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand"
                  >
                    {item.reference}
                  </Link>
                  <br />
                  <span className="text-caption text-muted">
                    {t("passengers", { count: item.passengerCount })}
                    {/* "ไป-กลับ" must not break at its hyphen. */}
                    {item.roundTrip ? (
                      <>
                        {" · "}
                        <span className="whitespace-nowrap">{t("roundTrip")}</span>
                      </>
                    ) : null}
                  </span>
                </td>
                <td className="px-3.5 py-3.5">
                  {item.customerName}
                  <br />
                  <span className="text-caption break-all text-muted">{item.customerEmail}</span>
                </td>
                <td className="px-3.5 py-3.5">
                  {routeLabel(origin, destination, locale)}
                  <br />
                  <span className="text-caption tabular-nums">
                    <DepartureLine item={item} locale={locale} />
                  </span>
                </td>
                <td className="px-3.5 py-3.5 whitespace-nowrap tabular-nums">
                  {formatCurrency(Number(item.total))}
                </td>
                <td className="px-3.5 py-3.5">
                  {t(`reasons.${item.request.reason}`)}
                  {pending && item.request.note ? (
                    <>
                      <br />
                      <span className="line-clamp-1 text-caption text-muted">
                        {item.request.note}
                      </span>
                    </>
                  ) : null}
                </td>
                <td className="px-3.5 py-3.5">
                  {pending ? (
                    <HistoryBadge previous={item.previousRequests} />
                  ) : (
                    <ResultBadge status={item.request.status} />
                  )}
                </td>
                <td className="px-3.5 py-3.5 text-caption whitespace-nowrap text-muted tabular-nums">
                  {pending ? (
                    formatDateTime(item.request.createdAt, locale)
                  ) : (
                    <DecidedByCell item={item} locale={locale} />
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
