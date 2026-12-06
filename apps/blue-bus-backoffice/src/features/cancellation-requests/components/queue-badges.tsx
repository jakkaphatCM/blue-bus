import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import { historyBadge } from "../utils/queue";
import type { CancellationRequestStatus } from "../types";

/** "ครั้งแรก" (grey) or "เคยขอ N ครั้ง" (orange): earlier requests of the customer. */
export function HistoryBadge({ previous }: { previous: number }) {
  const t = useTranslations("cancellations.history");
  const badge = historyBadge(previous);
  const first = badge === "first";
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border px-2 py-0.5 text-xs font-semibold whitespace-nowrap",
        first
          ? "border-divider bg-page text-muted"
          : "border-warn-border bg-warn-subtle text-warn-foreground",
      )}
    >
      {first ? t("first") : t("count", { count: badge.count })}
    </span>
  );
}

const RESULT_TONE: Record<CancellationRequestStatus, string> = {
  pending: "border-warn-border bg-warn-subtle text-warn-foreground",
  approved: "border-success-border bg-success-subtle text-success-foreground",
  rejected: "border-danger-border bg-danger-subtle text-danger-foreground",
  withdrawn: "border-divider bg-page text-muted",
  lapsed: "border-divider bg-page text-muted",
};

export function ResultBadge({ status }: { status: CancellationRequestStatus }) {
  const t = useTranslations("cancellations.result");
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-1 text-caption font-semibold whitespace-nowrap",
        RESULT_TONE[status],
      )}
    >
      {t(status)}
    </span>
  );
}
