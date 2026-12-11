import { useTranslations } from "next-intl";
import { useId, type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { cn } from "@/lib/utils";

/**
 * One dashboard card: a titled white panel. `action` sits at the right of the
 * title; `stackBelowLg` puts it under the title on mobile instead (the range
 * control).
 */
export function DashboardCard({
  title,
  action,
  stackBelowLg = false,
  testId,
  className,
  children,
}: {
  title: ReactNode;
  action?: ReactNode;
  stackBelowLg?: boolean;
  testId?: string;
  className?: string;
  children: ReactNode;
}) {
  const titleId = useId();
  return (
    <section
      aria-labelledby={titleId}
      data-testid={testId}
      className={cn(
        "flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5",
        className,
      )}
    >
      <div
        className={cn(
          "flex justify-between gap-3",
          stackBelowLg ? "flex-col lg:flex-row lg:items-center" : "items-center",
        )}
      >
        <h2 id={titleId} className="text-base font-semibold">
          {title}
        </h2>
        {action}
      </div>
      {children}
    </section>
  );
}

/** A card's body while its request loads. */
export function CardSkeleton({ rows = 3 }: { rows?: number }) {
  return (
    <div aria-hidden="true" data-testid="dashboard-loading" className="flex flex-col gap-2">
      {Array.from({ length: rows }, (_, i) => (
        <div key={i} className="h-10 animate-pulse rounded-field bg-surface-sunken" />
      ))}
    </div>
  );
}

/** A card's body when its request failed: the message and a retry. */
export function CardError({
  onRetry,
  live = true,
}: {
  onRetry: () => void;
  /** False when a sibling card already announces the same failure. */
  live?: boolean;
}) {
  const t = useTranslations("dashboard");
  return (
    <Alert tone="error" role={live ? "alert" : "status"}>
      <div className="flex flex-wrap items-center gap-3">
        <span>{t("loadError")}</span>
        <Button intent="outline" size="sm" onClick={onRetry}>
          {t("retry")}
        </Button>
      </div>
    </Alert>
  );
}
