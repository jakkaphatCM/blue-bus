"use client";

import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { useErrorText } from "@/hooks/use-error-text";
import { parseApiError } from "@/lib/api-error";

export function SkeletonList() {
  const t = useTranslations("trips");
  return (
    <ul aria-label={t("loading")} aria-busy="true" className="flex flex-col gap-2.5">
      <li className="h-31 animate-pulse rounded-card border border-line bg-surface lg:h-22.5" />
      <li className="h-31 animate-pulse rounded-card border border-line bg-surface lg:h-22.5" />
    </ul>
  );
}

export function ResultsError({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  const t = useTranslations("trips");
  const { formError } = useErrorText();
  return (
    <Alert tone="error" data-testid="trip-results-error" className="items-center">
      <span className="flex flex-wrap items-center justify-between gap-3">
        <span>
          {parseApiError(error).status === 400 ? formError("VALIDATION_FAILED") : t("error")}
        </span>
        <Button intent="outline" size="sm" data-testid="trip-results-retry" onClick={onRetry}>
          {t("retry")}
        </Button>
      </span>
    </Alert>
  );
}

export function EmptyResults() {
  const t = useTranslations("trips");
  return (
    <div
      data-testid="trip-results-empty"
      className="flex flex-col gap-1.5 rounded-card border border-line bg-surface px-4 py-6 text-center lg:py-10"
    >
      <p className="text-base font-semibold">{t("emptyTitle")}</p>
      <p className="text-sm leading-relaxed text-muted">{t("emptyHint")}</p>
    </div>
  );
}
