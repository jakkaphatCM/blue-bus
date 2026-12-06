"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { formatCurrency } from "@/lib/format-currency";
import type { CancellationQueueItem, CancellationTab } from "../types";
import { formatDateTime } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { decidedAtOf, decidedBy } from "../utils/queue";
import { HistoryBadge, ResultBadge } from "./queue-badges";
import { DepartureLine } from "./queue-table";

export function QueueCard({ item, tab }: { item: CancellationQueueItem; tab: CancellationTab }) {
  const t = useTranslations("cancellations");
  const locale = useLocale() as "th" | "en";
  const pending = tab === "pending";
  const { origin, destination } = item.firstLeg.trip;
  const by = decidedBy(item.request.status, item.decidedByName);
  return (
    <li>
      <article
        data-testid="cancellation-card"
        className="relative flex flex-col gap-3 rounded-card border border-line bg-surface p-4 focus-within:border-brand"
      >
        <div className="flex items-center justify-between gap-2">
          <Link
            href={`/admin/cancellations/${item.request.id}`}
            className="text-lg font-bold tracking-widest text-brand-hover tabular-nums no-underline after:absolute after:inset-0 after:rounded-card after:content-[''] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
          >
            {item.reference}
          </Link>
          {pending ? (
            <HistoryBadge previous={item.previousRequests} />
          ) : (
            <ResultBadge status={item.request.status} />
          )}
        </div>
        <div className="flex flex-col gap-0.5 text-lead">
          <span className="leading-snug font-semibold">
            {routeLabel(origin, destination, locale)}
          </span>
          <span className="text-sm tabular-nums">
            <DepartureLine item={item} locale={locale} />
            {item.roundTrip ? <span className="text-muted"> · {t("roundTrip")}</span> : null}
          </span>
        </div>
        <span className="text-sm">
          {item.customerName} · {t(`reasons.${item.request.reason}`)}
        </span>
        <div className="flex items-center justify-between gap-3">
          <span className="text-sm text-muted tabular-nums">
            {t("passengers", { count: item.passengerCount })} ·{" "}
            <b className="text-base font-bold text-ink">{formatCurrency(Number(item.total))}</b>
          </span>
          <span className="text-caption text-muted tabular-nums">
            {pending
              ? formatDateTime(item.request.createdAt, locale)
              : [
                  decidedAtOf(item) ? formatDateTime(decidedAtOf(item) ?? "", locale) : null,
                  by === null
                    ? null
                    : by.kind === "customer"
                      ? t("decidedBy.customer")
                      : t("decidedBy.admin", { name: by.name }),
                ]
                  .filter(Boolean)
                  .join(" · ")}
          </span>
        </div>
      </article>
    </li>
  );
}
