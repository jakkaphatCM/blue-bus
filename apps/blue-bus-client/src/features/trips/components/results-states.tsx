"use client";

import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { useErrorText } from "@/hooks/use-error-text";
import { parseApiError } from "@/lib/api-error";

/** A placeholder shaped like a trip card: times, then bus type, seats, price (and the button from lg). */
function SkeletonCard() {
  return (
    <li className="flex flex-col gap-2.5 rounded-card border border-line bg-surface px-4 py-3.5 lg:flex-row lg:items-center lg:gap-7 lg:px-6 lg:py-4">
      <div className="flex items-end gap-2.5 lg:w-95 lg:flex-none">
        <span className="h-8 w-16 rounded-md bg-line" />
        <span className="mb-3.5 h-0.5 flex-1 rounded-full bg-line" />
        <span className="h-8 w-16 rounded-md bg-line" />
      </div>
      <div className="flex items-center justify-between gap-3 border-t border-line pt-2.5 lg:flex-1 lg:border-0 lg:pt-0">
        <span className="h-5 w-16 rounded-full bg-line" />
        <span className="h-4 w-20 rounded-md bg-line" />
        <span className="h-5 w-20 rounded-md bg-line" />
        <span className="hidden h-11 w-37.5 rounded-field bg-line lg:block" />
      </div>
    </li>
  );
}

export function SkeletonList() {
  const t = useTranslations("trips");
  return (
    <ul
      aria-label={t("loading")}
      aria-busy="true"
      data-testid="trip-results-loading"
      className="flex animate-pulse flex-col gap-2.5 motion-reduce:animate-none"
    >
      <SkeletonCard />
      <SkeletonCard />
      <SkeletonCard />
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

/** Filters left nothing, though the day has trips: say how many and offer to clear. */
export function NoMatchResults({ total, onClear }: { total: number; onClear: () => void }) {
  const t = useTranslations("trips.filters");
  return (
    <div
      data-testid="trip-results-no-match"
      className="flex flex-col items-center gap-1.5 rounded-card border border-line bg-surface px-4 py-6 text-center lg:py-10"
    >
      <p className="text-base font-semibold">{t("noMatchTitle")}</p>
      <p className="text-sm leading-relaxed text-muted">{t("noMatchHint", { total })}</p>
      <Button intent="outline" size="sm" data-testid="no-match-clear" onClick={onClear}>
        {t("clear")}
      </Button>
    </div>
  );
}
