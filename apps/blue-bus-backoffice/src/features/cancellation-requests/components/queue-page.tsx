"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { cn } from "@/lib/utils";
import { useCancellationCount, useCancellationQueue } from "../api/use-cancellation-requests";
import type { CancellationTab } from "../types";
import type { StaleNotice } from "../utils/decision";
import { flattenPages } from "../utils/queue";
import { QueueCard } from "./queue-card";
import { QueueTable } from "./queue-table";

const TABS: readonly CancellationTab[] = ["pending", "decided"];

function tabHref(tab: CancellationTab): string {
  return tab === "pending" ? "/admin/cancellations" : "/admin/cancellations?tab=decided";
}

function Tabs({ active }: { active: CancellationTab }) {
  const t = useTranslations("cancellations");
  // The pending count is its own query (not the loaded items), so it is right before the list loads.
  const { data } = useCancellationCount();
  const count = data?.pending ?? 0;
  return (
    <nav
      aria-label={t("tabs.label")}
      className="flex gap-1 self-start rounded-xl bg-divider/60 p-1 max-md:self-stretch"
    >
      {TABS.map((tab) => (
        <Link
          key={tab}
          href={tabHref(tab)}
          aria-current={tab === active ? "page" : undefined}
          data-testid={`cancellation-tab-${tab}`}
          className={cn(
            "flex min-h-10 flex-1 items-center justify-center gap-1.5 rounded-lg px-3.5 text-lead font-semibold whitespace-nowrap no-underline hover:no-underline",
            tab === active ? "bg-surface text-ink shadow-sm" : "text-muted hover:text-ink",
          )}
        >
          {t(`tabs.${tab}`)}
          {tab === "pending" && count > 0 ? (
            <span className="inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-brand px-1.5 text-xs text-brand-foreground">
              {count > 99 ? "99+" : count}
            </span>
          ) : null}
        </Link>
      ))}
    </nav>
  );
}

function Skeleton() {
  return (
    <div aria-hidden="true" className="flex flex-col gap-3" data-testid="cancellation-loading">
      {[0, 1, 2].map((i) => (
        <div key={i} className="h-24 animate-pulse rounded-card border border-line bg-surface" />
      ))}
    </div>
  );
}

/** A5: a decision failed because the request changed while its page was open. */
function StaleAlert({ notice, tab }: { notice: StaleNotice; tab: CancellationTab }) {
  const t = useTranslations("cancellations");
  const router = useRouter();
  return (
    <Alert tone="error" data-testid="cancellation-stale">
      <div className="flex flex-wrap items-start gap-x-3 gap-y-2">
        <span className="min-w-0 flex-1">
          <b>{t("stale.title", { reference: notice.reference })}</b>{" "}
          {notice.reason ? t(`blocked.${notice.reason}`) : t("stale.body")}
        </span>
        <Button
          intent="outline"
          size="sm"
          data-testid="cancellation-stale-dismiss"
          // Drop the query so a reload does not show the notice again.
          onClick={() => {
            router.replace(tabHref(tab), { scroll: false });
          }}
        >
          {t("stale.dismiss")}
        </Button>
      </div>
    </Alert>
  );
}

export function QueuePage({
  tab,
  stale = null,
}: {
  tab: CancellationTab;
  stale?: StaleNotice | null;
}) {
  const t = useTranslations("cancellations");
  const query = useCancellationQueue(tab);
  const items = flattenPages(query.data?.pages ?? []);

  return (
    <div data-testid="cancellation-queue" className="flex flex-1 flex-col gap-4">
      <div className="flex flex-col gap-1.5">
        <h1 className="text-title leading-tight font-bold">{t("title")}</h1>
        <p className="text-lead text-muted">{t("subtitle")}</p>
      </div>
      {stale ? <StaleAlert notice={stale} tab={tab} /> : null}
      <Tabs active={tab} />
      <div aria-live="polite" aria-busy={query.isPending} className="flex flex-col gap-4">
        {query.isPending ? <Skeleton /> : null}
        {query.isError ? (
          <Alert tone="error">
            <div className="flex flex-wrap items-center gap-3">
              <span>{t("loadError")}</span>
              <Button
                intent="outline"
                size="sm"
                // Retry what failed: the next page, or a refetch (initial load or background refresh).
                onClick={() =>
                  void (query.isFetchNextPageError ? query.fetchNextPage() : query.refetch())
                }
              >
                {t("retry")}
              </Button>
            </div>
          </Alert>
        ) : null}
        {query.data && items.length === 0 ? (
          <div
            data-testid="cancellation-empty"
            className="flex min-h-40 items-center justify-center rounded-card border-2 border-dashed border-divider p-6 text-center text-lead text-muted"
          >
            {t(`empty.${tab}`)}
          </div>
        ) : null}
        {items.length > 0 ? (
          <>
            <div className="max-md:hidden">
              <QueueTable items={items} tab={tab} />
            </div>
            <ul className="flex flex-col gap-3 md:hidden">
              {items.map((item) => (
                <QueueCard key={item.request.id} item={item} tab={tab} />
              ))}
            </ul>
          </>
        ) : null}
        {query.hasNextPage ? (
          <Button
            intent="outline"
            className="self-center"
            disabled={query.isFetchingNextPage}
            onClick={() => void query.fetchNextPage()}
          >
            {t("loadMore")}
          </Button>
        ) : null}
      </div>
    </div>
  );
}
