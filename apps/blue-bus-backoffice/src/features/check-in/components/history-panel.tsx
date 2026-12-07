"use client";

import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { useCheckInHistory } from "../api/use-check-in";
import { HistoryList } from "./history-list";

function PanelSkeleton() {
  return (
    <div aria-hidden="true" data-testid="staff-trip-loading" className="flex flex-col gap-2.5">
      {[0, 1, 2].map((i) => (
        <div key={i} className="h-16 animate-pulse rounded-card border border-line bg-surface" />
      ))}
    </div>
  );
}

/** The history tab's data wrapper: skeleton, retryable error, then the list. */
export function HistoryPanel({ tripId, viewerId }: { tripId: string; viewerId: string }) {
  const t = useTranslations("checkIn");
  const query = useCheckInHistory(tripId);
  if (query.isPending) return <PanelSkeleton />;
  if (!query.data) {
    return (
      <Alert tone="error">
        <div className="flex flex-wrap items-center gap-3">
          <span>{t("loadError")}</span>
          <Button
            intent="outline"
            size="sm"
            onClick={() => {
              void query.refetch();
            }}
          >
            {t("retry")}
          </Button>
        </div>
      </Alert>
    );
  }
  return <HistoryList items={query.data} viewerId={viewerId} />;
}
